package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChannelKeyAESGCMEncryptionAtRest(t *testing.T) {
	truncateTables(t)
	t.Setenv("CHANNEL_KEY_SECRET", "unit-test-master-secret-32-bytes!!")

	ch := &Channel{
		Name:   "openai-prod",
		Type:   1,
		Key:    "sk-live-secret-upstream-key-12345",
		Status: common.ChannelStatusEnabled,
		Models: "gpt-4o",
		Group:  "default",
	}
	require.NoError(t, DB.Create(ch).Error)
	// AfterSave must keep plaintext in memory for immediate relay usage.
	assert.Equal(t, "sk-live-secret-upstream-key-12345", ch.Key)
	assert.Equal(t, 1, ch.KeyCipherVersion)

	// Raw DB column must be ciphertext prefixed with enc:v1:, never plaintext.
	var storedKey string
	require.NoError(t, DB.Table("channels").Where("id = ?", ch.Id).Select(commonKeyCol).Scan(&storedKey).Error)
	assert.Contains(t, storedKey, common.ChannelKeyCipherPrefix)
	assert.NotContains(t, storedKey, "sk-live-secret")

	// AfterFind must transparently decrypt back to plaintext.
	var loaded Channel
	require.NoError(t, DB.First(&loaded, ch.Id).Error)
	assert.Equal(t, "sk-live-secret-upstream-key-12345", loaded.Key)
}

func TestDualLedgerBonusFirstConsumeAndPaidFirstRefund(t *testing.T) {
	truncateTables(t)

	user := &User{
		Username:   "ledger_user",
		Password:   "hashed_pw_12345",
		Status:     common.UserStatusEnabled,
		Quota:      1500, // 1000 paid + 500 bonus
		BonusQuota: 500,
	}
	require.NoError(t, DB.Create(user).Error)

	// Settle 800 total usage -> 500 bonus + 300 paid consumed
	require.NoError(t, DecreaseUserQuota(user.Id, 800, true))
	paidConsumed, bonusConsumed := ConsumeUserBonusSplit(user.Id, 800)
	assert.Equal(t, int64(300), paidConsumed)
	assert.Equal(t, int64(500), bonusConsumed)

	var afterConsume User
	require.NoError(t, DB.First(&afterConsume, user.Id).Error)
	assert.Equal(t, 700, afterConsume.Quota)
	assert.Equal(t, int64(0), afterConsume.BonusQuota)

	// Partial refund of 200 -> paid-first restores 200 to paid balance (bonus stays 0)
	require.NoError(t, IncreaseUserQuota(user.Id, 200, true))
	refPaid, refBonus := RefundUserBonusSplit(user.Id, 200, paidConsumed, bonusConsumed)
	assert.Equal(t, int64(200), refPaid)
	assert.Equal(t, int64(0), refBonus)

	require.NoError(t, DB.First(&afterConsume, user.Id).Error)
	assert.Equal(t, 900, afterConsume.Quota)
	assert.Equal(t, int64(0), afterConsume.BonusQuota)

	// Refund remaining 600 (100 remaining paid + 500 bonus) -> restores 500 bonus
	require.NoError(t, IncreaseUserQuota(user.Id, 600, true))
	refPaid2, refBonus2 := RefundUserBonusSplit(user.Id, 600, paidConsumed-refPaid, bonusConsumed-refBonus)
	assert.Equal(t, int64(100), refPaid2)
	assert.Equal(t, int64(500), refBonus2)

	require.NoError(t, DB.First(&afterConsume, user.Id).Error)
	assert.Equal(t, 1500, afterConsume.Quota)
	assert.Equal(t, int64(500), afterConsume.BonusQuota)
}

func TestClickHouseDualLedgerLogDDLAndAlters(t *testing.T) {
	ddl := clickHouseLogCreateTableSQL(30)
	assert.Contains(t, ddl, "billing_user_id Int32 DEFAULT 0")
	assert.Contains(t, ddl, "paid_quota Int64 DEFAULT 0")
	assert.Contains(t, ddl, "bonus_quota Int64 DEFAULT 0")
	assert.Contains(t, ddl, "upstream_cost_quota Int64 DEFAULT 0")

	alters := clickHouseLogAlterStatements()
	require.Len(t, alters, 6)
	assert.Contains(t, alters[0], "ADD COLUMN IF NOT EXISTS billing_user_id")
	assert.Contains(t, alters[3], "ADD COLUMN IF NOT EXISTS upstream_cost_quota")
	assert.Contains(t, alters[4], "idx_billing_user_id")
}

func TestEnterpriseModeBPerSeatCapacityQuotaRenewalAndDisputeFreeze(t *testing.T) {
	truncateTables(t)

	admin := &User{
		Username:       "acme_admin",
		Password:       "hashed_pw_12345",
		Email:          "admin@acme.io",
		Status:         common.UserStatusEnabled,
		StripeCustomer: "cus_test_acme",
	}
	require.NoError(t, DB.Create(admin).Error)

	plan := &SubscriptionPlan{
		Title:         "Enterprise Team Seat",
		PlanType:      SubscriptionPlanTypeEnterpriseSeat,
		PriceAmount:   30,
		Currency:      "USD",
		DurationUnit:  SubscriptionDurationMonth,
		DurationValue: 1,
		MinSeats:      2,
		PerSeatQuota:  10000,
		Enabled:       true,
	}
	require.NoError(t, DB.Create(plan).Error)

	order := &SubscriptionOrder{
		UserId:          admin.Id,
		PlanId:          plan.Id,
		SeatQuantity:    2,
		Money:           60,
		TradeNo:         "stripe_sub_order_1",
		PaymentMethod:   PaymentMethodStripe,
		PaymentProvider: PaymentProviderStripe,
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, order.Insert())

	payloadBytes, err := common.Marshal(map[string]any{
		"stripe_subscription_id": "sub_acme_001",
		"stripe_item_id":         "si_acme_001",
		"tax_amount":             4.80,
	})
	require.NoError(t, err)
	require.NoError(t, CompleteSubscriptionOrder("stripe_sub_order_1", string(payloadBytes), PaymentProviderStripe, ""))

	capSummary, err := GetEnterpriseSeatCapacity(admin.Id)
	require.NoError(t, err)
	assert.Equal(t, common.AccountTypeEnterpriseAdmin, capSummary.AccountType)
	assert.Equal(t, 2, capSummary.SeatCapacity)
	require.NotNil(t, capSummary.Subscription)
	assert.Equal(t, int64(20000), capSummary.Subscription.AmountTotal)

	// Provision 2 seats (within purchased 2-seat capacity)
	seat1, err := CreateEnterpriseSeat(admin.Id, CreateEnterpriseSeatInput{
		Username:       "acme_dev1",
		Email:          "dev1@acme.io",
		Password:       "StrongPass123!",
		SeatQuotaLimit: 500,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(500), seat1.SeatQuotaLimit)

	_, err = CreateEnterpriseSeat(admin.Id, CreateEnterpriseSeatInput{
		Username:       "acme_dev2",
		Email:          "dev2@acme.io",
		Password:       "StrongPass123!",
		SeatQuotaLimit: 0, // unlimited within shared pool
	})
	require.NoError(t, err)

	// 3rd seat must be rejected because capacity is 2
	_, err = CreateEnterpriseSeat(admin.Id, CreateEnterpriseSeatInput{
		Username: "acme_dev3",
		Email:    "dev3@acme.io",
		Password: "StrongPass123!",
	})
	require.Error(t, err)

	// Enforce per-seat period quota limit on seat1 (limit=500)
	require.NoError(t, ReserveEnterpriseSeatQuota(seat1.Id, 400))
	require.ErrorIs(t, ReserveEnterpriseSeatQuota(seat1.Id, 150), ErrSeatQuotaLimitExceeded)
	AdjustEnterpriseSeatQuota(seat1.Id, -100)                     // settle down to 300
	require.NoError(t, ReserveEnterpriseSeatQuota(seat1.Id, 200)) // 300+200=500 succeeds

	// Stripe next-month invoice.paid renewal expands to 3 seats & resets seat_period_used to 0
	newEnd := capSummary.Subscription.EndTime + 30*24*3600
	require.NoError(t, RenewStripeSubscriptionByInvoice("sub_acme_001", "in_cycle_2", "https://pay.stripe.com/inv.pdf", newEnd, 3, 90, 7.2, 2.9))
	require.NoError(t, ReserveEnterpriseSeatQuota(seat1.Id, 400)) // succeeds after cycle reset!

	// Chargeback dispute freezes both admin and child seats
	frozenId, err := FreezeAccountOnStripeDispute("cus_test_acme", "dp_001", "fraudulent")
	require.NoError(t, err)
	assert.Equal(t, admin.Id, frozenId)

	var frozenSeat User
	require.NoError(t, DB.First(&frozenSeat, seat1.Id).Error)
	assert.Equal(t, common.UserStatusDisabled, frozenSeat.Status)
}

func TestPlatformRevenueAndMarginCalculation(t *testing.T) {
	truncateTables(t)
	prevUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 1000
	t.Cleanup(func() { common.QuotaPerUnit = prevUnit })

	now := common.GetTimestamp()
	costRatio := 0.75
	ch := &Channel{Name: "aws-bedrock-discount", Type: 33, Key: "ak-test", Status: 1, CostRatio: &costRatio}
	require.NoError(t, DB.Create(ch).Error)

	u := &User{Username: "paying_corp", Password: "pw", Status: common.UserStatusEnabled, Role: common.RoleCommonUser, Quota: 8000, BonusQuota: 2000}
	require.NoError(t, DB.Create(u).Error)

	require.NoError(t, DB.Create(&TopUp{
		UserId:          u.Id,
		Amount:          20,
		Money:           20.00,
		TaxAmount:       1.60,
		GatewayFee:      0.88,
		NetAmount:       19.12,
		TradeNo:         "stripe_rev_test_1",
		PaymentMethod:   PaymentMethodStripe,
		PaymentProvider: PaymentProviderStripe,
		CreateTime:      now - 60,
		CompleteTime:    now - 30,
		Status:          common.TopUpStatusSuccess,
	}).Error)

	require.NoError(t, DB.Create(&QuotaData{
		UserID:            u.Id,
		BillingUserID:     u.Id,
		Username:          u.Username,
		ModelName:         "claude-sonnet-4-6",
		ChannelID:         ch.Id,
		CreatedAt:         now - (now % 3600),
		Count:             10,
		TokenUsed:         50000,
		Quota:             12000, // $12.00 total billed
		PaidQuota:         10000, // $10.00 recognized paid revenue
		BonusQuota:        2000,  // $2.00 bonus marketing cost
		UpstreamCostQuota: 6000,  // $6.00 true upstream COGS (with 0.75 cost ratio)
	}).Error)

	overview, err := GetPlatformRevenueOverview(now-7200, now+3600)
	require.NoError(t, err)
	assert.InDelta(t, 20.00, overview.GrossCashReceiptsUSD, 0.001)
	assert.InDelta(t, 10.00, overview.RecognizedPaidRevenueUSD, 0.001)
	assert.InDelta(t, 2.00, overview.BonusMarketingCostUSD, 0.001)
	assert.InDelta(t, 6.00, overview.UpstreamProcurementCostUSD, 0.001)
	assert.InDelta(t, 6.00, overview.DeferredWalletLiabilityUSD, 0.001) // (8000 - 2000) / 1000 = $6.00
	// Net Gross Profit = $10.00 recognized - $6.00 upstream COGS - $0.88 gateway fee = $3.12
	assert.InDelta(t, 3.12, overview.NetGrossProfitUSD, 0.001)
	assert.InDelta(t, 31.20, overview.GrossMarginPct, 0.01)

	chRows, err := GetChannelProfitBreakdown(now-7200, now+3600)
	require.NoError(t, err)
	require.Len(t, chRows, 1)
	assert.InDelta(t, 0.75, chRows[0].CostRatio, 0.001)
	assert.InDelta(t, 4.00, chRows[0].GrossProfitUSD, 0.001)
}
