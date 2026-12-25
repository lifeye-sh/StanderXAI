package controller

import (
	"net/http"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stripe/stripe-go/v81"
	portalsession "github.com/stripe/stripe-go/v81/billingportal/session"
	stripesub "github.com/stripe/stripe-go/v81/subscription"
)

type SubscriptionStripePayRequest struct {
	PlanId       int `json:"plan_id"`
	SeatQuantity int `json:"seat_quantity"`
}

func SubscriptionRequestStripePay(c *gin.Context) {
	if !requirePaymentCompliance(c) {
		return
	}
	if c.GetInt("account_type") == common.AccountTypeEnterpriseSeat {
		common.ApiErrorT(c, "Enterprise seat members cannot purchase subscriptions directly")
		return
	}

	var req SubscriptionStripePayRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.PlanId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}

	plan, err := model.GetSubscriptionPlanById(req.PlanId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	plan.NormalizeDefaults()
	if !plan.Enabled {
		common.ApiErrorT(c, "Subscription plan is not enabled")
		return
	}
	if plan.StripePriceId == "" {
		common.ApiErrorT(c, "StripePriceId is not configured for this plan")
		return
	}
	if !strings.HasPrefix(setting.StripeApiSecret, "sk_") && !strings.HasPrefix(setting.StripeApiSecret, "rk_") {
		common.ApiErrorT(c, "Stripe is not configured or key is invalid")
		return
	}
	if setting.StripeWebhookSecret == "" {
		common.ApiErrorT(c, "Stripe webhook is not configured")
		return
	}

	seatQty := 1
	if plan.PlanType == model.SubscriptionPlanTypeEnterpriseSeat {
		seatQty = req.SeatQuantity
		if seatQty <= 0 {
			seatQty = plan.MinSeats
		}
		if seatQty < plan.MinSeats {
			common.ApiErrorT(c, "Seat quantity cannot be less than {{min}}", map[string]any{"min": plan.MinSeats})
			return
		}
		if plan.MaxSeats > 0 && seatQty > plan.MaxSeats {
			common.ApiErrorT(c, "Seat quantity cannot exceed {{max}}", map[string]any{"max": plan.MaxSeats})
			return
		}
	}

	userId := c.GetInt("id")
	user, err := model.GetUserById(userId, false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if user == nil {
		common.ApiErrorT(c, "User does not exist")
		return
	}

	if plan.MaxPurchasePerUser > 0 {
		count, err := model.CountUserSubscriptionsByPlan(userId, plan.Id)
		if err != nil {
			common.ApiError(c, err)
			return
		}
		if count >= int64(plan.MaxPurchasePerUser) {
			common.ApiErrorT(c, "Purchase limit for this plan has been reached")
			return
		}
	}

	returnPath := "/wallet"
	if plan.PlanType == model.SubscriptionPlanTypeEnterpriseSeat {
		returnPath = "/team-seats"
	}
	params := &stripe.CheckoutSessionParams{
		SuccessURL: stripe.String(paymentReturnPath(returnPath)),
		CancelURL:  stripe.String(paymentReturnPath("/subscriptions")),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(plan.StripePriceId),
				Quantity: stripe.Int64(int64(seatQty)),
			},
		},
		Mode: stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		TaxIDCollection: &stripe.CheckoutSessionTaxIDCollectionParams{
			Enabled: stripe.Bool(true),
		},
		AllowPromotionCodes: stripe.Bool(setting.StripePromotionCodesEnabled),
	}
	checkout, err := createStripeCheckoutSession(params, user.StripeCustomer, user.Email)
	if err != nil {
		logger.LogError(c.Request.Context(), common.LogText("Stripe failed to create subscription payment link user_id=%d plan_id=%d error=%q", userId, plan.Id, err.Error()))
		paymentError(c, common.NewMessage("Failed to start payment"))
		return
	}

	orderMoney := decimal.NewFromFloat(plan.PriceAmount).Mul(decimal.NewFromInt(int64(seatQty))).InexactFloat64()
	order := &model.SubscriptionOrder{
		UserId:          userId,
		PlanId:          plan.Id,
		SeatQuantity:    seatQty,
		Money:           orderMoney,
		TradeNo:         stripeTradeNo(checkout.ID),
		PaymentMethod:   model.PaymentMethodStripe,
		PaymentProvider: model.PaymentProviderStripe,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	if err := order.Insert(); err != nil {
		paymentError(c, common.NewMessage("Failed to create order"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"pay_link": checkout.URL,
		},
	})
}

type UpdateStripeSeatsRequest struct {
	SeatQuantity int `json:"seat_quantity"`
}

// UpdateStripeSubscriptionSeats dynamically scales purchased seats on an active
// Stripe enterprise subscription (Mode B).
func UpdateStripeSubscriptionSeats(c *gin.Context) {
	if !requirePaymentCompliance(c) {
		return
	}
	userId := c.GetInt("id")
	if c.GetInt("account_type") == common.AccountTypeEnterpriseSeat {
		common.ApiErrorT(c, "Only enterprise administrator accounts can manage seats.")
		return
	}
	var req UpdateStripeSeatsRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.SeatQuantity <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}

	summary, err := model.GetEnterpriseSeatCapacity(userId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if summary == nil || summary.Subscription == nil {
		common.ApiErrorT(c, "No active enterprise seat subscription found")
		return
	}
	if summary.Plan != nil {
		if req.SeatQuantity < summary.Plan.MinSeats {
			common.ApiErrorT(c, "Seat quantity cannot be less than {{min}}", map[string]any{"min": summary.Plan.MinSeats})
			return
		}
		if summary.Plan.MaxSeats > 0 && req.SeatQuantity > summary.Plan.MaxSeats {
			common.ApiErrorT(c, "Seat quantity cannot exceed {{max}}", map[string]any{"max": summary.Plan.MaxSeats})
			return
		}
	}
	if req.SeatQuantity < summary.ActiveSeats {
		common.ApiErrorT(c, "Disable or remove excess active seat members before reducing seat capacity below {{active}}", map[string]any{"active": summary.ActiveSeats})
		return
	}
	if req.SeatQuantity == summary.SeatCapacity {
		common.ApiSuccess(c, summary)
		return
	}

	stripeSubId := strings.TrimSpace(summary.Subscription.StripeSubscriptionId)
	stripeItemId := strings.TrimSpace(summary.Subscription.StripeItemId)
	if stripeSubId != "" && (strings.HasPrefix(setting.StripeApiSecret, "sk_") || strings.HasPrefix(setting.StripeApiSecret, "rk_")) {
		subClient := stripesub.Client{B: stripe.GetBackend(stripe.APIBackend), Key: setting.StripeApiSecret}
		if stripeItemId == "" {
			remoteSub, getErr := subClient.Get(stripeSubId, nil)
			if getErr != nil {
				common.ApiErrorT(c, "Failed to retrieve Stripe subscription")
				return
			}
			if remoteSub.Items != nil && len(remoteSub.Items.Data) > 0 {
				stripeItemId = remoteSub.Items.Data[0].ID
			}
		}
		if stripeItemId == "" {
			common.ApiErrorT(c, "Stripe subscription item is missing")
			return
		}
		proration := "always_invoice"
		if req.SeatQuantity < summary.SeatCapacity {
			proration = "none"
		}
		updateParams := &stripe.SubscriptionParams{
			ProrationBehavior: stripe.String(proration),
			Items: []*stripe.SubscriptionItemsParams{
				{
					ID:       stripe.String(stripeItemId),
					Quantity: stripe.Int64(int64(req.SeatQuantity)),
				},
			},
		}
		updatedSub, updErr := subClient.Update(stripeSubId, updateParams)
		if updErr != nil {
			logger.LogError(c.Request.Context(), common.LogText("Stripe failed to update subscription seat quantity user_id=%d sub_id=%s qty=%d error=%q", userId, stripeSubId, req.SeatQuantity, updErr.Error()))
			common.ApiErrorT(c, "Failed to update Stripe seat subscription")
			return
		}
		_ = model.SyncStripeSubscriptionLifecycle(stripeSubId, stripeItemId, req.SeatQuantity, string(updatedSub.Status), updatedSub.CancelAtPeriodEnd, updatedSub.CurrentPeriodEnd)
	} else {
		// Local / admin-bound enterprise subscription fallback when no Stripe sub ID is attached
		_ = model.DB.Model(&model.UserSubscription{}).
			Where("id = ?", summary.Subscription.Id).
			Updates(map[string]any{
				"seat_quantity": req.SeatQuantity,
				"amount_total":  summary.Plan.EffectiveQuotaForSeats(req.SeatQuantity),
				"updated_at":    common.GetTimestamp(),
			}).Error
	}

	updatedSummary, _ := model.GetEnterpriseSeatCapacity(userId)
	common.ApiSuccess(c, updatedSummary)
}

// CreateStripeBillingPortalSession opens the official Stripe Customer Portal so
// overseas customers can download compliant PDF Tax Invoices, manage VAT/EIN
// tax IDs, and update saved payment methods.
func CreateStripeBillingPortalSession(c *gin.Context) {
	if c.GetInt("account_type") == common.AccountTypeEnterpriseSeat {
		common.ApiErrorT(c, "Billing portal is managed by your enterprise administrator")
		return
	}
	if !strings.HasPrefix(setting.StripeApiSecret, "sk_") && !strings.HasPrefix(setting.StripeApiSecret, "rk_") {
		common.ApiErrorT(c, "Stripe is not configured or key is invalid")
		return
	}
	userId := c.GetInt("id")
	user, err := model.GetUserById(userId, true)
	if err != nil || user == nil {
		common.ApiErrorT(c, "User does not exist")
		return
	}
	if strings.TrimSpace(user.StripeCustomer) == "" {
		common.ApiErrorT(c, "Complete at least one Stripe payment or subscription first to initialize your Stripe billing profile")
		return
	}
	client := portalsession.Client{B: stripe.GetBackend(stripe.APIBackend), Key: setting.StripeApiSecret}
	portal, err := client.New(&stripe.BillingPortalSessionParams{
		Customer:  stripe.String(user.StripeCustomer),
		ReturnURL: stripe.String(paymentReturnPath("/wallet")),
	})
	if err != nil {
		logger.LogError(c.Request.Context(), common.LogText("Stripe failed to create billing portal session user_id=%d error=%q", userId, err.Error()))
		common.ApiErrorT(c, "Failed to open Stripe billing portal")
		return
	}
	common.ApiSuccess(c, gin.H{"url": portal.URL})
}
