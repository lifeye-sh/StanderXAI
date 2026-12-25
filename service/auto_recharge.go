package service

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/bytedance/gopkg/util/gopool"
	"github.com/shopspring/decimal"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/customer"
	"github.com/stripe/stripe-go/v81/paymentintent"
)

var (
	autoRechargeMu       sync.Mutex
	autoRechargeLastRuns = make(map[int]int64)
)

const autoRechargeCooldownSeconds = 120

// TriggerAutoRechargeIfNeeded checks asynchronously whether a user's wallet has
// dropped below their configured auto_recharge_threshold, and charges their
// saved default Stripe payment method off-session.
func TriggerAutoRechargeIfNeeded(userId int) {
	if userId <= 0 {
		return
	}
	if !strings.HasPrefix(setting.StripeApiSecret, "sk_") && !strings.HasPrefix(setting.StripeApiSecret, "rk_") {
		return
	}

	now := time.Now().Unix()
	autoRechargeMu.Lock()
	if last, ok := autoRechargeLastRuns[userId]; ok && now-last < autoRechargeCooldownSeconds {
		autoRechargeMu.Unlock()
		return
	}
	autoRechargeLastRuns[userId] = now
	autoRechargeMu.Unlock()

	gopool.Go(func() {
		var user model.User
		if err := model.DB.Select("id", "status", "quota", "stripe_customer", "auto_recharge_enabled", "auto_recharge_threshold", "auto_recharge_amount_usd").
			First(&user, userId).Error; err != nil {
			return
		}
		if !user.AutoRechargeEnabled || user.Status != common.UserStatusEnabled || user.StripeCustomer == "" {
			return
		}
		if user.AutoRechargeAmountUSD < 5 || int64(user.Quota) > user.AutoRechargeThreshold {
			return
		}

		custClient := customer.Client{B: stripe.GetBackend(stripe.APIBackend), Key: setting.StripeApiSecret}
		cust, err := custClient.Get(user.StripeCustomer, nil)
		if err != nil || cust == nil {
			common.SysLog(common.LogText("auto-recharge skipped: failed to fetch stripe customer for user %d: %v", userId, err))
			return
		}
		var pmID string
		if cust.InvoiceSettings != nil && cust.InvoiceSettings.DefaultPaymentMethod != nil {
			pmID = cust.InvoiceSettings.DefaultPaymentMethod.ID
		}
		if pmID == "" {
			common.SysLog(common.LogText("auto-recharge skipped: user %d has no default Stripe payment method", userId))
			return
		}

		cents := decimal.NewFromFloat(user.AutoRechargeAmountUSD).Mul(decimal.NewFromInt(100)).IntPart()
		if cents < 500 {
			return
		}
		creditedQuota, clampErr := common.WalletQuotaFromDecimalStrict(
			decimal.NewFromFloat(user.AutoRechargeAmountUSD).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
		)
		if clampErr != nil || creditedQuota <= 0 {
			return
		}
		if capErr := model.ValidateTopUpQuotaCapacity(userId, creditedQuota); capErr != nil {
			return
		}

		piClient := paymentintent.Client{B: stripe.GetBackend(stripe.APIBackend), Key: setting.StripeApiSecret}
		pi, err := piClient.New(&stripe.PaymentIntentParams{
			Amount:        stripe.Int64(cents),
			Currency:      stripe.String("usd"),
			Customer:      stripe.String(user.StripeCustomer),
			PaymentMethod: stripe.String(pmID),
			OffSession:    stripe.Bool(true),
			Confirm:       stripe.Bool(true),
			Description:   stripe.String(fmt.Sprintf("New API Auto-Recharge ($%.2f)", user.AutoRechargeAmountUSD)),
		})
		if err != nil || pi == nil || pi.Status != stripe.PaymentIntentStatusSucceeded {
			common.SysLog(common.LogText("auto-recharge payment failed for user %d: %v", userId, err))
			return
		}

		tradeNo := "stripe_auto_" + pi.ID
		topUp := &model.TopUp{
			UserId:          userId,
			Amount:          int64(user.AutoRechargeAmountUSD),
			Money:           user.AutoRechargeAmountUSD,
			NetAmount:       user.AutoRechargeAmountUSD,
			TradeNo:         tradeNo,
			PaymentMethod:   model.PaymentMethodStripe,
			PaymentProvider: model.PaymentProviderStripe,
			CreateTime:      now,
			CompleteTime:    time.Now().Unix(),
			Status:          common.TopUpStatusSuccess,
		}
		if err := topUp.Insert(); err != nil {
			return
		}
		_ = model.IncreaseUserQuota(userId, creditedQuota, true)
		model.RecordLog(userId, model.LogTypeTopup, common.NewMessage("Auto-recharged ${{amount}} via Stripe saved payment method", map[string]any{
			"amount": fmt.Sprintf("%.2f", user.AutoRechargeAmountUSD),
		}))
	})
}
