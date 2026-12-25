package model

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// AttachStripeInvoiceMetadata attaches invoice ID, PDF URL, and tax amount to
// the latest succeeded Stripe TopUp of the customer when not yet populated.
func AttachStripeInvoiceMetadata(customerId string, invoiceId string, invoicePdf string, taxUSD float64) error {
	customerId = strings.TrimSpace(customerId)
	if customerId == "" || invoiceId == "" {
		return nil
	}
	var user User
	if err := DB.Select("id").Where("stripe_customer = ?", customerId).First(&user).Error; err != nil {
		return nil
	}
	updates := map[string]any{
		"stripe_invoice_id": invoiceId,
		"invoice_pdf_url":   invoicePdf,
	}
	if taxUSD > 0 {
		updates["tax_amount"] = taxUSD
	}
	return DB.Model(&TopUp{}).
		Where("user_id = ? AND payment_provider = ? AND stripe_invoice_id = ''", user.Id, PaymentProviderStripe).
		Order("id desc").
		Limit(1).
		Updates(updates).Error
}

// ApplyStripeRefundByCustomer claws back wallet quota on a Stripe refund and
// records the refunded dollar value on the customer's latest Stripe order.
func ApplyStripeRefundByCustomer(customerId string, chargeId string, refundedUSD float64) error {
	customerId = strings.TrimSpace(customerId)
	if customerId == "" || refundedUSD <= 0 {
		return nil
	}
	var user User
	if err := DB.Where("stripe_customer = ?", customerId).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	clawbackQuota := common.QuotaFromDecimal(
		decimal.NewFromFloat(refundedUSD).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
	)
	err := DB.Transaction(func(tx *gorm.DB) error {
		var topup TopUp
		if findErr := lockForUpdate(tx).
			Where("user_id = ? AND payment_provider = ? AND status IN ?",
				user.Id, PaymentProviderStripe, []string{common.TopUpStatusSuccess, common.TopUpStatusRefunded}).
			Order("id desc").
			First(&topup).Error; findErr == nil {
			deltaUSD := max(0, refundedUSD-topup.RefundAmount)
			if deltaUSD == 0 {
				clawbackQuota = 0
				return nil
			}
			clawbackQuota = common.QuotaFromDecimal(
				decimal.NewFromFloat(deltaUSD).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
			)
			topup.RefundAmount = refundedUSD
			topup.Status = common.TopUpStatusRefunded
			if saveErr := tx.Save(&topup).Error; saveErr != nil {
				return saveErr
			}
		}
		if clawbackQuota > 0 {
			if updErr := tx.Model(&User{}).
				Where("id = ?", user.Id).
				Update("quota", gorm.Expr("quota - ?", clawbackQuota)).Error; updErr != nil {
				return updErr
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if clawbackQuota > 0 {
		_ = cacheDecrUserQuota(user.Id, int64(clawbackQuota))
		RecordLog(user.Id, LogTypeRefund, common.NewMessage("Stripe payment refunded (${{amount}}, charge {{charge}}), quota deducted: {{quota}}", map[string]any{
			"amount": fmt.Sprintf("%.2f", refundedUSD),
			"charge": chargeId,
			"quota":  logger.FormatQuota(clawbackQuota),
		}))
	}
	return nil
}

// FreezeAccountOnStripeDispute freezes an account (and any child enterprise
// seats + sessions) immediately upon a Stripe chargeback dispute.
func FreezeAccountOnStripeDispute(customerId string, disputeId string, reason string) (int, error) {
	customerId = strings.TrimSpace(customerId)
	if customerId == "" {
		return 0, errors.New("empty stripe customer id")
	}
	var user User
	if err := DB.Where("stripe_customer = ?", customerId).First(&user).Error; err != nil {
		return 0, err
	}
	var childSeatIds []int
	err := DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&User{}).Where("id = ?", user.Id).Updates(map[string]any{
			"status": common.UserStatusDisabled,
			"remark": fmt.Sprintf("Auto-frozen due to Stripe dispute %s (%s)", disputeId, reason),
		}).Error; err != nil {
			return err
		}
		_, _ = IncrementUserAuthVersionWithTx(tx, user.Id)
		_ = tx.Model(&Token{}).Where("user_id = ?", user.Id).Update("status", common.TokenStatusDisabled).Error
		_ = tx.Model(&TopUp{}).
			Where("user_id = ? AND payment_provider = ?", user.Id, PaymentProviderStripe).
			Order("id desc").Limit(1).
			Updates(map[string]any{
				"dispute_status": "disputed:" + reason,
				"status":         common.TopUpStatusDisputed,
			}).Error

		if err := tx.Model(&User{}).
			Where("parent_user_id = ? AND account_type = ?", user.Id, common.AccountTypeEnterpriseSeat).
			Pluck("id", &childSeatIds).Error; err == nil && len(childSeatIds) > 0 {
			_ = tx.Model(&User{}).Where("id IN ?", childSeatIds).Update("status", common.UserStatusDisabled).Error
			_ = tx.Model(&Token{}).Where("user_id IN ?", childSeatIds).Update("status", common.TokenStatusDisabled).Error
			for _, sid := range childSeatIds {
				_, _ = IncrementUserAuthVersionWithTx(tx, sid)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	_, _ = RevokeAllUserSessions(user.Id, "stripe_chargeback_dispute")
	_ = PublishUserAuthCache(user.Id)
	for _, sid := range childSeatIds {
		_, _ = RevokeAllUserSessions(sid, "stripe_chargeback_dispute")
		_ = PublishUserAuthCache(sid)
	}
	return user.Id, nil
}

// ---------------------------------------------------------------------------
// Platform Financial & Gross Margin Analytics (Root / Admin)
// ---------------------------------------------------------------------------

type PlatformRevenueOverview struct {
	StartTimestamp             int64   `json:"start_timestamp"`
	EndTimestamp               int64   `json:"end_timestamp"`
	GrossCashReceiptsUSD       float64 `json:"gross_cash_receipts_usd"`
	TaxCollectedUSD            float64 `json:"tax_collected_usd"`
	GatewayFeesUSD             float64 `json:"gateway_fees_usd"`
	RefundedUSD                float64 `json:"refunded_usd"`
	NetCashReceiptsUSD         float64 `json:"net_cash_receipts_usd"`
	DeferredWalletLiabilityUSD float64 `json:"deferred_wallet_liability_usd"`
	RecognizedPaidRevenueUSD   float64 `json:"recognized_paid_revenue_usd"`
	BonusMarketingCostUSD      float64 `json:"bonus_marketing_cost_usd"`
	TotalBilledUsageUSD        float64 `json:"total_billed_usage_usd"`
	UpstreamProcurementCostUSD float64 `json:"upstream_procurement_cost_usd"`
	NetGrossProfitUSD          float64 `json:"net_gross_profit_usd"`
	GrossMarginPct             float64 `json:"gross_margin_pct"`
	DisputedOrdersCount        int64   `json:"disputed_orders_count"`
}

type DailyRevenuePoint struct {
	Date                     string  `json:"date"`
	CashReceiptsUSD          float64 `json:"cash_receipts_usd"`
	TaxUSD                   float64 `json:"tax_usd"`
	GatewayFeeUSD            float64 `json:"gateway_fee_usd"`
	RefundedUSD              float64 `json:"refunded_usd"`
	RecognizedPaidRevenueUSD float64 `json:"recognized_paid_revenue_usd"`
	BonusMarketingCostUSD    float64 `json:"bonus_marketing_cost_usd"`
	UpstreamCostUSD          float64 `json:"upstream_cost_usd"`
	NetGrossProfitUSD        float64 `json:"net_gross_profit_usd"`
	GrossMarginPct           float64 `json:"gross_margin_pct"`
}

type ChannelProfitRow struct {
	ChannelId                int     `json:"channel_id"`
	ChannelName              string  `json:"channel_name"`
	ChannelType              int     `json:"channel_type"`
	CostRatio                float64 `json:"cost_ratio"`
	BalanceUSD               float64 `json:"balance_usd"`
	RequestCount             int64   `json:"request_count"`
	TokenUsed                int64   `json:"token_used"`
	BilledUsageUSD           float64 `json:"billed_usage_usd"`
	RecognizedPaidRevenueUSD float64 `json:"recognized_paid_revenue_usd"`
	UpstreamCostUSD          float64 `json:"upstream_cost_usd"`
	GrossProfitUSD           float64 `json:"gross_profit_usd"`
	GrossMarginPct           float64 `json:"gross_margin_pct"`
}

type CustomerProfitRow struct {
	BillingUserId            int     `json:"billing_user_id"`
	Username                 string  `json:"username"`
	CompanyName              string  `json:"company_name"`
	AccountType              int     `json:"account_type"`
	ActiveSeats              int64   `json:"active_seats"`
	RequestCount             int64   `json:"request_count"`
	RecognizedPaidRevenueUSD float64 `json:"recognized_paid_revenue_usd"`
	BonusConsumedUSD         float64 `json:"bonus_consumed_usd"`
	UpstreamCostUSD          float64 `json:"upstream_cost_usd"`
	GrossProfitUSD           float64 `json:"gross_profit_usd"`
	GrossMarginPct           float64 `json:"gross_margin_pct"`
}

func quotaToUSD(q int64) float64 {
	if common.QuotaPerUnit <= 0 || q == 0 {
		return 0
	}
	return decimal.NewFromInt(q).Div(decimal.NewFromFloat(common.QuotaPerUnit)).Round(4).InexactFloat64()
}

func computeMarginPct(profit, revenue float64) float64 {
	if revenue <= 0 {
		return 0
	}
	return decimal.NewFromFloat(profit).Div(decimal.NewFromFloat(revenue)).Mul(decimal.NewFromInt(100)).Round(2).InexactFloat64()
}

func GetPlatformRevenueOverview(startTs int64, endTs int64) (*PlatformRevenueOverview, error) {
	var cashAgg struct {
		GrossCash float64 `gorm:"column:gross_cash"`
		TaxSum    float64 `gorm:"column:tax_sum"`
		FeeSum    float64 `gorm:"column:fee_sum"`
		RefundSum float64 `gorm:"column:refund_sum"`
	}
	if err := DB.Model(&TopUp{}).
		Select("COALESCE(SUM(money), 0) AS gross_cash, COALESCE(SUM(tax_amount), 0) AS tax_sum, COALESCE(SUM(gateway_fee), 0) AS fee_sum, COALESCE(SUM(refund_amount), 0) AS refund_sum").
		Where("status IN ? AND complete_time >= ? AND complete_time <= ?",
			[]string{common.TopUpStatusSuccess, common.TopUpStatusRefunded}, startTs, endTs).
		Scan(&cashAgg).Error; err != nil {
		return nil, err
	}

	var disputedCount int64
	_ = DB.Model(&TopUp{}).
		Where("(status = ? OR dispute_status <> '') AND create_time >= ? AND create_time <= ?",
			common.TopUpStatusDisputed, startTs, endTs).
		Count(&disputedCount).Error

	var usageAgg struct {
		TotalQuota        int64 `gorm:"column:total_quota"`
		PaidQuota         int64 `gorm:"column:paid_quota"`
		BonusQuota        int64 `gorm:"column:bonus_quota"`
		UpstreamCostQuota int64 `gorm:"column:upstream_cost_quota"`
	}
	if err := DB.Table("quota_data").
		Select("COALESCE(SUM(quota), 0) AS total_quota, COALESCE(SUM(paid_quota), 0) AS paid_quota, COALESCE(SUM(bonus_quota), 0) AS bonus_quota, COALESCE(SUM(upstream_cost_quota), 0) AS upstream_cost_quota").
		Where("created_at >= ? AND created_at <= ?", startTs, endTs).
		Scan(&usageAgg).Error; err != nil {
		return nil, err
	}

	// Deferred revenue liability: unconsumed paid wallet quota of regular / enterprise users
	var walletUsers []struct {
		Quota      int64 `gorm:"column:quota"`
		BonusQuota int64 `gorm:"column:bonus_quota"`
	}
	_ = DB.Model(&User{}).
		Select("quota, bonus_quota").
		Where("role < ? AND status = ? AND quota > 0", common.RoleAdminUser, common.UserStatusEnabled).
		Scan(&walletUsers).Error
	var totalDeferredQuota int64
	for _, u := range walletUsers {
		paidRemain := max(int64(0), u.Quota-max(int64(0), u.BonusQuota))
		totalDeferredQuota += paidRemain
	}

	recognizedUSD := quotaToUSD(usageAgg.PaidQuota)
	bonusCostUSD := quotaToUSD(usageAgg.BonusQuota)
	billedUSD := quotaToUSD(usageAgg.TotalQuota)
	upstreamCostUSD := quotaToUSD(usageAgg.UpstreamCostQuota)
	netCash := max(0, cashAgg.GrossCash-cashAgg.RefundSum-cashAgg.FeeSum)
	grossProfit := decimal.NewFromFloat(recognizedUSD).
		Sub(decimal.NewFromFloat(upstreamCostUSD)).
		Sub(decimal.NewFromFloat(cashAgg.FeeSum)).
		Round(4).InexactFloat64()

	return &PlatformRevenueOverview{
		StartTimestamp:             startTs,
		EndTimestamp:               endTs,
		GrossCashReceiptsUSD:       cashAgg.GrossCash,
		TaxCollectedUSD:            cashAgg.TaxSum,
		GatewayFeesUSD:             cashAgg.FeeSum,
		RefundedUSD:                cashAgg.RefundSum,
		NetCashReceiptsUSD:         netCash,
		DeferredWalletLiabilityUSD: quotaToUSD(totalDeferredQuota),
		RecognizedPaidRevenueUSD:   recognizedUSD,
		BonusMarketingCostUSD:      bonusCostUSD,
		TotalBilledUsageUSD:        billedUSD,
		UpstreamProcurementCostUSD: upstreamCostUSD,
		NetGrossProfitUSD:          grossProfit,
		GrossMarginPct:             computeMarginPct(grossProfit, recognizedUSD),
		DisputedOrdersCount:        disputedCount,
	}, nil
}

func GetDailyRevenueTrend(startTs int64, endTs int64) ([]DailyRevenuePoint, error) {
	byDate := make(map[string]*DailyRevenuePoint)
	ensureDay := func(ts int64) *DailyRevenuePoint {
		day := time.Unix(ts, 0).UTC().Format("2006-01-02")
		pt, ok := byDate[day]
		if !ok {
			pt = &DailyRevenuePoint{Date: day}
			byDate[day] = pt
		}
		return pt
	}

	var topups []TopUp
	if err := DB.Select("money", "tax_amount", "gateway_fee", "refund_amount", "complete_time").
		Where("status IN ? AND complete_time >= ? AND complete_time <= ?",
			[]string{common.TopUpStatusSuccess, common.TopUpStatusRefunded}, startTs, endTs).
		Find(&topups).Error; err != nil {
		return nil, err
	}
	for _, t := range topups {
		pt := ensureDay(t.CompleteTime)
		pt.CashReceiptsUSD += t.Money
		pt.TaxUSD += t.TaxAmount
		pt.GatewayFeeUSD += t.GatewayFee
		pt.RefundedUSD += t.RefundAmount
	}

	var hourlyUsage []struct {
		CreatedAt         int64 `gorm:"column:created_at"`
		PaidQuota         int64 `gorm:"column:paid_quota"`
		BonusQuota        int64 `gorm:"column:bonus_quota"`
		UpstreamCostQuota int64 `gorm:"column:upstream_cost_quota"`
	}
	if err := DB.Table("quota_data").
		Select("created_at, COALESCE(SUM(paid_quota), 0) AS paid_quota, COALESCE(SUM(bonus_quota), 0) AS bonus_quota, COALESCE(SUM(upstream_cost_quota), 0) AS upstream_cost_quota").
		Where("created_at >= ? AND created_at <= ?", startTs, endTs).
		Group("created_at").
		Scan(&hourlyUsage).Error; err != nil {
		return nil, err
	}
	for _, u := range hourlyUsage {
		pt := ensureDay(u.CreatedAt)
		pt.RecognizedPaidRevenueUSD += quotaToUSD(u.PaidQuota)
		pt.BonusMarketingCostUSD += quotaToUSD(u.BonusQuota)
		pt.UpstreamCostUSD += quotaToUSD(u.UpstreamCostQuota)
	}

	// Collect and sort chronologically in UTC
	dates := make([]string, 0, len(byDate))
	for d := range byDate {
		dates = append(dates, d)
	}
	for i := 0; i < len(dates); i++ {
		for j := i + 1; j < len(dates); j++ {
			if dates[j] < dates[i] {
				dates[i], dates[j] = dates[j], dates[i]
			}
		}
	}
	result := make([]DailyRevenuePoint, 0, len(dates))
	for _, d := range dates {
		pt := byDate[d]
		pt.NetGrossProfitUSD = decimal.NewFromFloat(pt.RecognizedPaidRevenueUSD).
			Sub(decimal.NewFromFloat(pt.UpstreamCostUSD)).
			Sub(decimal.NewFromFloat(pt.GatewayFeeUSD)).
			Round(4).InexactFloat64()
		pt.GrossMarginPct = computeMarginPct(pt.NetGrossProfitUSD, pt.RecognizedPaidRevenueUSD)
		result = append(result, *pt)
	}
	return result, nil
}

func GetChannelProfitBreakdown(startTs int64, endTs int64) ([]ChannelProfitRow, error) {
	var raw []struct {
		ChannelID         int   `gorm:"column:channel_id"`
		Count             int64 `gorm:"column:count"`
		TokenUsed         int64 `gorm:"column:token_used"`
		Quota             int64 `gorm:"column:quota"`
		PaidQuota         int64 `gorm:"column:paid_quota"`
		UpstreamCostQuota int64 `gorm:"column:upstream_cost_quota"`
	}
	if err := DB.Table("quota_data").
		Select("channel_id, COALESCE(SUM(count), 0) AS count, COALESCE(SUM(token_used), 0) AS token_used, COALESCE(SUM(quota), 0) AS quota, COALESCE(SUM(paid_quota), 0) AS paid_quota, COALESCE(SUM(upstream_cost_quota), 0) AS upstream_cost_quota").
		Where("created_at >= ? AND created_at <= ? AND channel_id > 0", startTs, endTs).
		Group("channel_id").
		Order("upstream_cost_quota DESC").
		Scan(&raw).Error; err != nil {
		return nil, err
	}

	var channels []Channel
	_ = DB.Select("id", "name", "type", "cost_ratio", "balance").Find(&channels).Error
	chMap := make(map[int]Channel, len(channels))
	for _, c := range channels {
		chMap[c.Id] = c
	}

	rows := make([]ChannelProfitRow, 0, len(raw))
	for _, r := range raw {
		ch := chMap[r.ChannelID]
		rev := quotaToUSD(r.PaidQuota)
		cost := quotaToUSD(r.UpstreamCostQuota)
		profit := decimal.NewFromFloat(rev).Sub(decimal.NewFromFloat(cost)).Round(4).InexactFloat64()
		rows = append(rows, ChannelProfitRow{
			ChannelId:                r.ChannelID,
			ChannelName:              ch.Name,
			ChannelType:              ch.Type,
			CostRatio:                ch.EffectiveCostRatio(),
			BalanceUSD:               ch.Balance,
			RequestCount:             r.Count,
			TokenUsed:                r.TokenUsed,
			BilledUsageUSD:           quotaToUSD(r.Quota),
			RecognizedPaidRevenueUSD: rev,
			UpstreamCostUSD:          cost,
			GrossProfitUSD:           profit,
			GrossMarginPct:           computeMarginPct(profit, rev),
		})
	}
	return rows, nil
}

func GetCustomerProfitBreakdown(startTs int64, endTs int64, limit int) ([]CustomerProfitRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var raw []struct {
		BillingUserID     int   `gorm:"column:billing_user_id"`
		Count             int64 `gorm:"column:count"`
		PaidQuota         int64 `gorm:"column:paid_quota"`
		BonusQuota        int64 `gorm:"column:bonus_quota"`
		UpstreamCostQuota int64 `gorm:"column:upstream_cost_quota"`
	}
	if err := DB.Table("quota_data").
		Select("CASE WHEN billing_user_id > 0 THEN billing_user_id ELSE user_id END AS billing_user_id, COALESCE(SUM(count), 0) AS count, COALESCE(SUM(paid_quota), 0) AS paid_quota, COALESCE(SUM(bonus_quota), 0) AS bonus_quota, COALESCE(SUM(upstream_cost_quota), 0) AS upstream_cost_quota").
		Where("created_at >= ? AND created_at <= ?", startTs, endTs).
		Group("CASE WHEN billing_user_id > 0 THEN billing_user_id ELSE user_id END").
		Order("paid_quota DESC").
		Limit(limit).
		Scan(&raw).Error; err != nil {
		return nil, err
	}

	ids := make([]int, 0, len(raw))
	for _, r := range raw {
		if r.BillingUserID > 0 {
			ids = append(ids, r.BillingUserID)
		}
	}
	userMap := make(map[int]User, len(ids))
	seatCounts := make(map[int]int64, len(ids))
	if len(ids) > 0 {
		var users []User
		_ = DB.Select("id", "username", "company_name", "account_type").Where("id IN ?", ids).Find(&users).Error
		for _, u := range users {
			userMap[u.Id] = u
		}
		var sc []struct {
			ParentID int   `gorm:"column:parent_user_id"`
			Cnt      int64 `gorm:"column:cnt"`
		}
		_ = DB.Model(&User{}).
			Select("parent_user_id, COUNT(*) AS cnt").
			Where("parent_user_id IN ? AND account_type = ? AND status = ?", ids, common.AccountTypeEnterpriseSeat, common.UserStatusEnabled).
			Group("parent_user_id").
			Scan(&sc).Error
		for _, s := range sc {
			seatCounts[s.ParentID] = s.Cnt
		}
	}

	rows := make([]CustomerProfitRow, 0, len(raw))
	for _, r := range raw {
		u := userMap[r.BillingUserID]
		rev := quotaToUSD(r.PaidQuota)
		cost := quotaToUSD(r.UpstreamCostQuota)
		profit := decimal.NewFromFloat(rev).Sub(decimal.NewFromFloat(cost)).Round(4).InexactFloat64()
		rows = append(rows, CustomerProfitRow{
			BillingUserId:            r.BillingUserID,
			Username:                 u.Username,
			CompanyName:              u.CompanyName,
			AccountType:              u.AccountType,
			ActiveSeats:              seatCounts[r.BillingUserID],
			RequestCount:             r.Count,
			RecognizedPaidRevenueUSD: rev,
			BonusConsumedUSD:         quotaToUSD(r.BonusQuota),
			UpstreamCostUSD:          cost,
			GrossProfitUSD:           profit,
			GrossMarginPct:           computeMarginPct(profit, rev),
		})
	}
	return rows, nil
}
