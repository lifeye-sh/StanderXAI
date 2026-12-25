package controller

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/checkout/session"
	"github.com/stripe/stripe-go/v81/price"
	"github.com/stripe/stripe-go/v81/webhook"
)

var stripeAdaptor = &StripeAdaptor{}

// StripePayRequest represents a payment request for Stripe checkout.
type StripePayRequest struct {
	// Amount uses the configured display unit, including raw tokens in TOKENS mode.
	Amount int64 `json:"amount"`
	// PaymentMethod specifies the payment method (e.g., "stripe").
	PaymentMethod string `json:"payment_method"`
	// SuccessURL is the optional custom URL to redirect after successful payment.
	// If empty, defaults to the server's console log page.
	SuccessURL string `json:"success_url,omitempty"`
	// CancelURL is the optional custom URL to redirect when payment is canceled.
	// If empty, defaults to the server's console topup page.
	CancelURL string `json:"cancel_url,omitempty"`
}

type StripeAdaptor struct {
	currencyMu sync.Mutex
	priceID    string
	currency   stripe.Currency
	retryAfter time.Time
}

type stripeTopUpQuote struct {
	amount      int64
	creditQuota int
	creditUnits float64
	unitPrice   decimal.Decimal
	total       decimal.Decimal
}

func quoteStripeTopUp(amount int64, group string) (stripeTopUpQuote, error) {
	if minimum := minimumTopUp(setting.StripeMinTopUp); amount < minimum {
		return stripeTopUpQuote{}, common.NewMessage("Top-up amount cannot be less than {{min}}", map[string]any{"min": minimum})
	}
	q, err := unroundedTopUpQuantity(amount)
	if err != nil {
		return stripeTopUpQuote{}, err
	}
	// The limit is expressed in price units even when the request uses tokens.
	const maxUnits = 10000
	if q.units.GreaterThan(decimal.NewFromInt(maxUnits)) {
		maximum := int64(maxUnits)
		if operation_setting.GetQuotaDisplayType() == operation_setting.QuotaDisplayTypeTokens {
			maximum = decimal.NewFromInt(maxUnits).Mul(decimal.NewFromFloat(common.QuotaPerUnit)).Floor().IntPart()
		}
		return stripeTopUpQuote{}, common.NewMessage("Top-up amount cannot exceed {{max}}", map[string]any{"max": maximum})
	}
	unitPrice := setting.StripeUnitPrice
	ratio, total := q.paymentTerms(unitPrice, group)
	total = total.Round(2)
	if total.LessThanOrEqual(decimal.New(1, -2)) {
		return stripeTopUpQuote{}, common.NewMessage("Payment amount is too low")
	}
	// Apply the group ratio before rounding. The preset discount affects only the charge.
	quota, err := validateCreditedQuota(q.unroundedQuota.Mul(ratio))
	if err != nil {
		return stripeTopUpQuote{}, err
	}
	return stripeTopUpQuote{
		amount:      q.wholeUnits(),
		creditUnits: q.units.Mul(ratio).InexactFloat64(),
		creditQuota: quota,
		unitPrice:   decimal.NewFromFloat(unitPrice),
		total:       total,
	}, nil
}

func checkedStripeQuote(c *gin.Context, id int, amount int64, group string) (stripeTopUpQuote, bool) {
	// Do not sell a new top-up if this deployment would reject its webhook.
	if !isStripeTopUpEnabled() {
		paymentError(c, common.NewMessage("Unsupported payment channel"))
		return stripeTopUpQuote{}, false
	}
	quote, err := quoteStripeTopUp(amount, group)
	if err == nil {
		err = model.ValidateTopUpQuotaCapacity(id, quote.creditQuota)
	}
	if err != nil {
		paymentError(c, err)
		return stripeTopUpQuote{}, false
	}
	return quote, true
}

// A Price's currency is immutable. Keep only the current ID on this node
// so editing a quantity does not trigger a Stripe call on every keystroke.
// Checkout still verifies the actual subtotal independently of this cache.
func (a *StripeAdaptor) previewCurrency(ctx context.Context) stripe.Currency {
	a.currencyMu.Lock()
	defer a.currencyMu.Unlock()
	id := setting.StripePriceId
	if id == a.priceID && (a.currency != "" || time.Now().Before(a.retryAfter)) {
		return a.currency
	}
	// Share the lookup across previews even if the first one is superseded.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	p, err := stripeTopUpPrice(ctx, id)
	a.priceID = id
	if err != nil || p == nil || p.Currency == "" {
		a.currency = ""
		a.retryAfter = time.Now().Add(10 * time.Second)
		return ""
	}
	a.currency = p.Currency
	return a.currency
}

func (a *StripeAdaptor) RequestAmount(c *gin.Context, req *StripePayRequest) {
	id := c.GetInt("id")
	group, err := model.GetUserGroup(id, true)
	if err != nil {
		paymentError(c, common.NewMessage("Failed to get the user group"))
		return
	}
	quote, ok := checkedStripeQuote(c, id, req.Amount, group)
	if !ok {
		return
	}
	direct := quote.usesConfiguredPrice()
	if !direct || !quote.total.IsInteger() {
		currency := a.previewCurrency(c.Request.Context())
		// A direct Price ID works with a Checkout-only restricted key.
		// An adjusted line item already requires read access to the Price.
		if currency == "" && !direct {
			paymentError(c, common.NewMessage("Failed to start payment"))
			return
		}
		if currency != "" {
			if _, err := stripeMinorAmount(quote.total, currency); err != nil {
				paymentError(c, common.NewMessage("Invalid top-up amount"))
				return
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "success", "data": quote.total.StringFixed(2)})
}

func (*StripeAdaptor) RequestPay(c *gin.Context, req *StripePayRequest) {
	if c.GetInt("account_type") == common.AccountTypeEnterpriseSeat {
		paymentError(c, common.NewMessage("Enterprise seat members cannot top up directly"))
		return
	}
	if req.PaymentMethod != model.PaymentMethodStripe {
		paymentError(c, common.NewMessage("Unsupported payment channel"))
		return
	}
	if req.SuccessURL != "" && common.ValidateRedirectURL(req.SuccessURL) != nil {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage("Payment success redirect URL is not in the trusted domain list"), gin.H{"data": ""})
		return
	}

	if req.CancelURL != "" && common.ValidateRedirectURL(req.CancelURL) != nil {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage("Payment cancel redirect URL is not in the trusted domain list"), gin.H{"data": ""})
		return
	}

	id := c.GetInt("id")
	user, err := model.GetUserById(id, false)
	if err != nil || user == nil {
		paymentError(c, common.NewMessage("User does not exist"))
		return
	}
	quote, ok := checkedStripeQuote(c, id, req.Amount, user.Group)
	if !ok {
		return
	}

	checkout, err := createStripeTopUpSession(c.Request.Context(), user.StripeCustomer, user.Email, quote, req.SuccessURL, req.CancelURL)
	if err != nil {
		logger.LogError(c.Request.Context(), common.LogText("Stripe failed to create Checkout Session user_id=%d amount=%d error=%q", id, req.Amount, err.Error()))
		paymentError(c, common.NewMessage("Failed to start payment"))
		return
	}

	referenceId := stripeTradeNo(checkout.ID)
	chargedMoney := quote.total.InexactFloat64()
	topUp := &model.TopUp{
		UserId:          id,
		Amount:          quote.amount,
		CreditQuota:     &quote.creditQuota,
		Money:           quote.creditUnits,
		CheckoutMoney:   &chargedMoney,
		TradeNo:         referenceId,
		PaymentMethod:   model.PaymentMethodStripe,
		PaymentProvider: model.PaymentProviderStripe,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	err = topUp.Insert()
	if err != nil {
		logger.LogError(c.Request.Context(), common.LogText("Stripe failed to create top-up order user_id=%d trade_no=%s amount=%d error=%q", id, referenceId, req.Amount, err.Error()))
		paymentError(c, common.NewMessage("Failed to create order"))
		return
	}
	logger.LogInfo(c.Request.Context(), common.LogText("Stripe top-up order created user_id=%d trade_no=%s amount=%d money=%.2f", id, referenceId, req.Amount, chargedMoney))
	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"pay_link": checkout.URL,
		},
	})
}

func RequestStripeAmount(c *gin.Context) {
	var req StripePayRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		paymentError(c, common.NewMessage("Invalid parameters"))
		return
	}
	stripeAdaptor.RequestAmount(c, &req)
}

func RequestStripePay(c *gin.Context) {
	var req StripePayRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		paymentError(c, common.NewMessage("Invalid parameters"))
		return
	}
	stripeAdaptor.RequestPay(c, &req)
}

func StripeWebhook(c *gin.Context) {
	ctx := c.Request.Context()
	if !isStripeWebhookEnabled() {
		logger.LogWarn(ctx, common.LogText("Stripe webhook rejected reason=webhook_disabled path=%q client_ip=%s", c.Request.RequestURI, c.ClientIP()))
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		logger.LogError(ctx, common.LogText("Stripe webhook failed to read request body path=%q client_ip=%s error=%q", c.Request.RequestURI, c.ClientIP(), err.Error()))
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}

	signature := c.GetHeader("Stripe-Signature")
	event, err := webhook.ConstructEventWithOptions(payload, signature, setting.StripeWebhookSecret, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})

	if err != nil {
		logger.LogWarn(ctx, common.LogText("Stripe webhook signature verification failed path=%q client_ip=%s error=%q", c.Request.RequestURI, c.ClientIP(), err.Error()))
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	callerIp := c.ClientIP()
	logger.LogInfo(ctx, common.LogText("Stripe webhook signature verified event_type=%s client_ip=%s path=%q", string(event.Type), callerIp, c.Request.RequestURI))
	// A Stripe signature does not make a payer-supplied client_reference_id authoritative.
	if event.Data == nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	sessionID, _ := event.Data.Object["id"].(string)
	tradeNo := stripeTradeNo(sessionID)
	switch event.Type {
	case stripe.EventTypeCheckoutSessionCompleted:
		err = sessionCompleted(ctx, event, tradeNo, callerIp)
	case stripe.EventTypeCheckoutSessionExpired:
		sessionExpired(ctx, event, tradeNo)
	case stripe.EventTypeCheckoutSessionAsyncPaymentSucceeded:
		err = sessionAsyncPaymentSucceeded(ctx, event, tradeNo, callerIp)
	case stripe.EventTypeCheckoutSessionAsyncPaymentFailed:
		sessionAsyncPaymentFailed(ctx, tradeNo, callerIp)
	case stripe.EventTypeInvoicePaid:
		handleStripeInvoicePaid(ctx, event, callerIp)
	case stripe.EventTypeInvoicePaymentFailed:
		handleStripeInvoicePaymentFailed(ctx, event, callerIp)
	case stripe.EventTypeCustomerSubscriptionUpdated, stripe.EventTypeCustomerSubscriptionDeleted:
		handleStripeSubscriptionUpdated(ctx, event, callerIp)
	case stripe.EventTypeChargeRefunded:
		handleStripeChargeRefunded(ctx, event, callerIp)
	case stripe.EventTypeChargeDisputeCreated:
		handleStripeDisputeCreated(ctx, event, callerIp)
	default:
		logger.LogInfo(ctx, common.LogText("Stripe webhook ignored event event_type=%s client_ip=%s", string(event.Type), callerIp))
	}

	// A paid event is only acknowledged after the transaction commits. Stripe
	// also sends events for unrelated orders when an account is shared.
	if err != nil && !errors.Is(err, model.ErrTopUpNotFound) &&
		!errors.Is(err, model.ErrPaymentMethodMismatch) && !errors.Is(err, model.ErrTopUpStatusInvalid) &&
		!errors.Is(err, model.ErrSubscriptionOrderStatusInvalid) {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	c.Status(http.StatusOK)
}

func sessionCompleted(ctx context.Context, event stripe.Event, referenceId, callerIp string) error {
	customerId := event.GetObjectValue("customer")
	status := event.GetObjectValue("status")
	if "complete" != status {
		logger.LogWarn(ctx, common.LogText("Stripe checkout.completed has unexpected status, ignored trade_no=%s status=%s client_ip=%s", referenceId, status, callerIp))
		return nil
	}

	paymentStatus := event.GetObjectValue("payment_status")
	if paymentStatus != "paid" {
		logger.LogInfo(ctx, common.LogText("Stripe Checkout payment not completed, waiting for async result trade_no=%s payment_status=%s client_ip=%s", referenceId, paymentStatus, callerIp))
		return nil
	}

	return fulfillOrder(ctx, event, referenceId, customerId, callerIp)
}

// sessionAsyncPaymentSucceeded handles delayed payment methods (bank transfer, SEPA, etc.)
// that confirm payment after the checkout session completes.
func sessionAsyncPaymentSucceeded(ctx context.Context, event stripe.Event, referenceId, callerIp string) error {
	customerId := event.GetObjectValue("customer")
	logger.LogInfo(ctx, common.LogText("Stripe async payment succeeded trade_no=%s client_ip=%s", referenceId, callerIp))

	return fulfillOrder(ctx, event, referenceId, customerId, callerIp)
}

// sessionAsyncPaymentFailed marks orders as failed when delayed payment methods
// ultimately fail (e.g. bank transfer not received, SEPA rejected).
func sessionAsyncPaymentFailed(ctx context.Context, referenceId, callerIp string) {
	logger.LogWarn(ctx, common.LogText("Stripe async payment failed trade_no=%s client_ip=%s", referenceId, callerIp))

	if len(referenceId) == 0 {
		logger.LogWarn(ctx, common.LogText("Stripe async payment failed event missing order number client_ip=%s", callerIp))
		return
	}

	LockOrder(referenceId)
	defer UnlockOrder(referenceId)

	topUp := model.GetTopUpByTradeNo(referenceId)
	if topUp == nil {
		logger.LogWarn(ctx, common.LogText("Stripe async payment failed but local order not found trade_no=%s client_ip=%s", referenceId, callerIp))
		return
	}

	if topUp.PaymentProvider != model.PaymentProviderStripe {
		logger.LogWarn(ctx, common.LogText("Stripe async payment failed but order payment gateway mismatch trade_no=%s payment_provider=%s client_ip=%s", referenceId, topUp.PaymentProvider, callerIp))
		return
	}

	if topUp.Status != common.TopUpStatusPending {
		logger.LogInfo(ctx, common.LogText("Stripe async payment failed but order not pending, ignored trade_no=%s status=%s client_ip=%s", referenceId, topUp.Status, callerIp))
		return
	}

	topUp.Status = common.TopUpStatusFailed
	if err := topUp.Update(); err != nil {
		logger.LogError(ctx, common.LogText("Stripe failed to mark top-up order as failed trade_no=%s client_ip=%s error=%q", referenceId, callerIp, err.Error()))
		return
	}
	logger.LogInfo(ctx, common.LogText("Stripe top-up order marked as failed trade_no=%s client_ip=%s", referenceId, callerIp))
}

// fulfillOrder is the shared logic for crediting quota after payment is confirmed.
func fulfillOrder(ctx context.Context, event stripe.Event, referenceId string, customerId string, callerIp string) error {
	if len(referenceId) == 0 {
		logger.LogWarn(ctx, common.LogText("Stripe order completion missing order number client_ip=%s", callerIp))
		return nil
	}

	LockOrder(referenceId)
	defer UnlockOrder(referenceId)
	taxCents, _ := strconv.ParseFloat(safeStripeObjectValue(event, "total_details", "amount_tax"), 64)
	payload := map[string]any{
		"customer":               customerId,
		"amount_total":           event.GetObjectValue("amount_total"),
		"currency":               strings.ToUpper(event.GetObjectValue("currency")),
		"event_type":             string(event.Type),
		"stripe_subscription_id": event.GetObjectValue("subscription"),
		"stripe_invoice_id":      event.GetObjectValue("invoice"),
		"tax_amount":             taxCents / 100.0,
	}
	if err := model.CompleteSubscriptionOrder(referenceId, common.GetJsonString(payload), model.PaymentProviderStripe, ""); err == nil {
		logger.LogInfo(ctx, common.LogText("Stripe subscription order processed trade_no=%s event_type=%s client_ip=%s", referenceId, string(event.Type), callerIp))
		return nil
	} else if err != nil && !errors.Is(err, model.ErrSubscriptionOrderNotFound) {
		logger.LogError(ctx, common.LogText("Stripe subscription order processing failed trade_no=%s event_type=%s client_ip=%s error=%q", referenceId, string(event.Type), callerIp, err.Error()))
		return err
	}

	err := model.Recharge(referenceId, customerId, callerIp)
	if err != nil {
		logger.LogError(ctx, common.LogText("Stripe top-up processing failed trade_no=%s event_type=%s client_ip=%s error=%q", referenceId, string(event.Type), callerIp, err.Error()))
		return err
	}

	total, _ := strconv.ParseFloat(event.GetObjectValue("amount_total"), 64)
	currency := strings.ToUpper(event.GetObjectValue("currency"))
	logger.LogInfo(ctx, common.LogText("Stripe top-up succeeded trade_no=%s amount_total=%.2f currency=%s event_type=%s client_ip=%s", referenceId, total/100, currency, string(event.Type), callerIp))
	return nil
}

func sessionExpired(ctx context.Context, event stripe.Event, referenceId string) {
	status := event.GetObjectValue("status")
	if "expired" != status {
		logger.LogWarn(ctx, common.LogText("Stripe checkout.expired has unexpected status, ignored trade_no=%s status=%s", referenceId, status))
		return
	}

	if len(referenceId) == 0 {
		logger.LogWarn(ctx, common.LogText("Stripe checkout.expired missing order number"))
		return
	}

	// Subscription order expiration
	LockOrder(referenceId)
	defer UnlockOrder(referenceId)
	if err := model.ExpireSubscriptionOrder(referenceId, model.PaymentProviderStripe); err == nil {
		logger.LogInfo(ctx, common.LogText("Stripe subscription order expired trade_no=%s", referenceId))
		return
	} else if err != nil && !errors.Is(err, model.ErrSubscriptionOrderNotFound) {
		logger.LogError(ctx, common.LogText("Stripe subscription order expiry processing failed trade_no=%s error=%q", referenceId, err.Error()))
		return
	}

	err := model.UpdatePendingTopUpStatus(referenceId, model.PaymentProviderStripe, common.TopUpStatusExpired)
	if errors.Is(err, model.ErrTopUpNotFound) {
		logger.LogWarn(ctx, common.LogText("Stripe top-up order not found, cannot mark as expired trade_no=%s", referenceId))
		return
	}
	if err != nil {
		logger.LogError(ctx, common.LogText("Stripe top-up order expiry processing failed trade_no=%s error=%q", referenceId, err.Error()))
		return
	}

	logger.LogInfo(ctx, common.LogText("Stripe top-up order expired trade_no=%s", referenceId))
}

// The order key binds one local order to one server-created Checkout Session
// without exposing the session ID in wallet history.
func stripeTradeNo(sessionID string) string {
	if sessionID == "" {
		return ""
	}
	return fmt.Sprintf("stripe_%x", common.Sha256Raw([]byte(sessionID))[:16])
}

// A Stripe Price may specify fractional minor units. Only a charge must
// be integral. See https://docs.stripe.com/currencies.
func stripeMinorUnits(amount decimal.Decimal, currency stripe.Currency) decimal.Decimal {
	switch currency {
	case "bhd", "jod", "kwd", "omr", "tnd":
		// Stripe UAE supports these currencies in thousandths. The quote
		// is rounded to two decimals so the last digit is always zero.
		return amount.Shift(3)
	case "bif", "clp", "djf", "gnf", "jpy", "kmf", "krw", "mga", "pyg", "rwf", "vnd", "vuv", "xaf", "xof", "xpf":
		return amount
	default:
		return amount.Shift(2)
	}
}

func stripeMinorAmount(amount decimal.Decimal, currency stripe.Currency) (int64, error) {
	if currency == "" {
		return 0, errors.New("missing Stripe currency")
	}
	// ISK and UGX require two trailing zeroes even for whole-unit charges.
	if (currency == "isk" || currency == "ugx") && !amount.IsInteger() {
		return 0, errors.New("Stripe currency requires whole units")
	}
	amount = stripeMinorUnits(amount, currency)
	if !amount.IsPositive() || !amount.IsInteger() || amount.GreaterThan(decimal.NewFromInt(math.MaxInt64)) {
		return 0, errors.New("amount cannot be represented in Stripe currency")
	}
	return amount.IntPart(), nil
}

func stripeTopUpPrice(ctx context.Context, id string) (*stripe.Price, error) {
	key := setting.StripeApiSecret
	if id == "" || (!strings.HasPrefix(key, "sk_") && !strings.HasPrefix(key, "rk_")) {
		return nil, errors.New("invalid Stripe price configuration")
	}
	client := price.Client{B: stripe.GetBackend(stripe.APIBackend), Key: key}
	params := &stripe.PriceParams{}
	params.Context = ctx
	return client.Get(id, params)
}

func (q stripeTopUpQuote) usesConfiguredPrice() bool {
	return q.amount > 0 && q.unitPrice.Mul(decimal.NewFromInt(q.amount)).Equal(q.total)
}

func (q stripeTopUpQuote) lineItem(ctx context.Context) (*stripe.CheckoutSessionLineItemParams, error) {
	priceID := setting.StripePriceId
	// Ordinary whole-unit purchases keep using the configured Price directly.
	if q.usesConfiguredPrice() {
		return &stripe.CheckoutSessionLineItemParams{Price: stripe.String(priceID), Quantity: stripe.Int64(q.amount)}, nil
	}
	// Use the adjusted total without changing the number of units purchased.
	// Keep the configured product, currency and tax behavior for the inline price.
	p, err := stripeTopUpPrice(ctx, priceID)
	if err != nil {
		return nil, err
	}
	if !p.Active || p.Type != stripe.PriceTypeOneTime || p.BillingScheme != stripe.PriceBillingSchemePerUnit ||
		p.CustomUnitAmount != nil || p.TransformQuantity != nil || p.Product == nil || p.Product.ID == "" {
		return nil, errors.New("Stripe top-up requires an active one-time per-unit price")
	}
	unit := decimal.NewFromInt(p.UnitAmount)
	if p.UnitAmountDecimal > 0 && !math.IsInf(p.UnitAmountDecimal, 0) {
		unit = decimal.NewFromFloat(p.UnitAmountDecimal)
	}
	if !stripeMinorUnits(q.unitPrice, p.Currency).Equal(unit) {
		return nil, errors.New("Stripe price differs from the configured top-up unit price")
	}
	total, err := stripeMinorAmount(q.total, p.Currency)
	if err != nil {
		return nil, err
	}
	data := &stripe.CheckoutSessionLineItemPriceDataParams{
		Currency:   stripe.String(string(p.Currency)),
		Product:    stripe.String(p.Product.ID),
		UnitAmount: stripe.Int64(total),
	}
	if p.TaxBehavior == stripe.PriceTaxBehaviorExclusive || p.TaxBehavior == stripe.PriceTaxBehaviorInclusive {
		data.TaxBehavior = stripe.String(string(p.TaxBehavior))
	}
	return &stripe.CheckoutSessionLineItemParams{PriceData: data, Quantity: stripe.Int64(1)}, nil
}

func createStripeTopUpSession(ctx context.Context, customerId, email string, quote stripeTopUpQuote, successURL, cancelURL string) (*stripe.CheckoutSession, error) {
	if !strings.HasPrefix(setting.StripeApiSecret, "sk_") && !strings.HasPrefix(setting.StripeApiSecret, "rk_") {
		return nil, errors.New("invalid Stripe API key")
	}
	item, err := quote.lineItem(ctx)
	if err != nil {
		return nil, err
	}

	// Use custom URLs if provided, otherwise use defaults
	if successURL == "" {
		successURL = paymentReturnPath("/usage-logs")
	}
	if cancelURL == "" {
		cancelURL = paymentReturnPath("/wallet")
	}

	params := &stripe.CheckoutSessionParams{
		SuccessURL:          stripe.String(successURL),
		CancelURL:           stripe.String(cancelURL),
		LineItems:           []*stripe.CheckoutSessionLineItemParams{item},
		Mode:                stripe.String(string(stripe.CheckoutSessionModePayment)),
		AllowPromotionCodes: stripe.Bool(setting.StripePromotionCodesEnabled),
		TaxIDCollection: &stripe.CheckoutSessionTaxIDCollectionParams{
			Enabled: stripe.Bool(true),
		},
		InvoiceCreation: &stripe.CheckoutSessionInvoiceCreationParams{
			Enabled: stripe.Bool(true),
		},
	}

	params.Context = ctx
	checkout, err := createStripeCheckoutSession(params, customerId, email)
	if err != nil {
		return nil, err
	}
	// Compare before customer-entered promotion codes and taxes.
	expected, err := stripeMinorAmount(quote.total, checkout.Currency)
	if err != nil || checkout.AmountSubtotal != expected {
		if checkout.Status == stripe.CheckoutSessionStatusOpen {
			client := session.Client{B: stripe.GetBackend(stripe.APIBackend), Key: setting.StripeApiSecret}
			expire := &stripe.CheckoutSessionExpireParams{}
			expire.Context = ctx
			if _, expireErr := client.Expire(checkout.ID, expire); expireErr != nil {
				return nil, fmt.Errorf("failed to expire Stripe Checkout with mismatched subtotal: %w", expireErr)
			}
		}
		return nil, errors.New("Stripe Checkout subtotal differs from the top-up quote")
	}
	return checkout, nil
}

func createStripeCheckoutSession(params *stripe.CheckoutSessionParams, customerId, email string) (*stripe.CheckoutSession, error) {
	if customerId == "" {
		if email != "" {
			params.CustomerEmail = stripe.String(email)
		}

		params.CustomerCreation = stripe.String(string(stripe.CheckoutSessionCustomerCreationAlways))
	} else {
		params.Customer = stripe.String(customerId)
	}

	client := session.Client{B: stripe.GetBackend(stripe.APIBackend), Key: setting.StripeApiSecret}
	checkout, err := client.New(params)
	if err != nil {
		return nil, err
	}
	if checkout.ID == "" || checkout.URL == "" {
		return nil, errors.New("Stripe returned an incomplete Checkout Session")
	}
	return checkout, nil
}
func safeStripeObjectValue(event stripe.Event, keys ...string) string {
	if event.Data == nil || event.Data.Object == nil {
		return ""
	}
	var current any = event.Data.Object
	for _, key := range keys {
		switch node := current.(type) {
		case map[string]any:
			next, ok := node[key]
			if !ok || next == nil {
				return ""
			}
			current = next
		case []any:
			idx, err := strconv.Atoi(key)
			if err != nil || idx < 0 || idx >= len(node) || node[idx] == nil {
				return ""
			}
			current = node[idx]
		default:
			return ""
		}
	}
	switch v := current.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func handleStripeInvoicePaid(ctx context.Context, event stripe.Event, callerIp string) {
	billingReason := event.GetObjectValue("billing_reason")
	stripeSubId := event.GetObjectValue("subscription")
	invoiceId := event.GetObjectValue("id")
	invoicePdf := event.GetObjectValue("invoice_pdf")
	amountPaidCents, _ := strconv.ParseFloat(event.GetObjectValue("amount_paid"), 64)
	taxCents, _ := strconv.ParseFloat(event.GetObjectValue("tax"), 64)

	// Subscription renewal cycle (initial subscription_create is already fulfilled via checkout.session.completed)
	if stripeSubId != "" && billingReason == "subscription_cycle" {
		periodEnd, _ := strconv.ParseInt(safeStripeObjectValue(event, "lines", "data", "0", "period", "end"), 10, 64)
		seatQty, _ := strconv.Atoi(safeStripeObjectValue(event, "lines", "data", "0", "quantity"))
		moneyUSD := amountPaidCents / 100.0
		taxUSD := taxCents / 100.0
		if err := model.RenewStripeSubscriptionByInvoice(stripeSubId, invoiceId, invoicePdf, periodEnd, seatQty, moneyUSD, taxUSD, 0); err != nil {
			logger.LogError(ctx, common.LogText("Stripe subscription renewal failed sub_id=%s invoice=%s ip=%s err=%q", stripeSubId, invoiceId, callerIp, err.Error()))
			return
		}
		logger.LogInfo(ctx, common.LogText("Stripe subscription renewed sub_id=%s invoice=%s seats=%d amount=%.2f", stripeSubId, invoiceId, seatQty, moneyUSD))
		return
	}

	// Attach invoice PDF URL to existing top-up / subscription order if matched
	if invoiceId != "" && invoicePdf != "" {
		_ = model.AttachStripeInvoiceMetadata(event.GetObjectValue("customer"), invoiceId, invoicePdf, taxCents/100.0)
	}
}

func handleStripeInvoicePaymentFailed(ctx context.Context, event stripe.Event, callerIp string) {
	stripeSubId := event.GetObjectValue("subscription")
	if stripeSubId == "" {
		return
	}
	if err := model.SyncStripeSubscriptionLifecycle(stripeSubId, "", 0, "past_due", false, 0); err != nil {
		logger.LogError(ctx, common.LogText("Stripe invoice.payment_failed sync error sub_id=%s ip=%s err=%q", stripeSubId, callerIp, err.Error()))
	}
}

func handleStripeSubscriptionUpdated(ctx context.Context, event stripe.Event, callerIp string) {
	stripeSubId := event.GetObjectValue("id")
	status := event.GetObjectValue("status")
	if event.Type == stripe.EventTypeCustomerSubscriptionDeleted {
		status = "canceled"
	}
	cancelAtPeriodEnd := event.GetObjectValue("cancel_at_period_end") == "true"
	periodEnd, _ := strconv.ParseInt(event.GetObjectValue("current_period_end"), 10, 64)
	itemId := safeStripeObjectValue(event, "items", "data", "0", "id")
	seatQty, _ := strconv.Atoi(safeStripeObjectValue(event, "items", "data", "0", "quantity"))
	if err := model.SyncStripeSubscriptionLifecycle(stripeSubId, itemId, seatQty, status, cancelAtPeriodEnd, periodEnd); err != nil {
		logger.LogError(ctx, common.LogText("Stripe subscription lifecycle sync failed sub_id=%s status=%s ip=%s err=%q", stripeSubId, status, callerIp, err.Error()))
	}
}

func handleStripeChargeRefunded(ctx context.Context, event stripe.Event, callerIp string) {
	customerId := event.GetObjectValue("customer")
	chargeId := event.GetObjectValue("id")
	refundedCents, _ := strconv.ParseFloat(event.GetObjectValue("amount_refunded"), 64)
	if refundedCents <= 0 {
		return
	}
	if err := model.ApplyStripeRefundByCustomer(customerId, chargeId, refundedCents/100.0); err != nil {
		logger.LogError(ctx, common.LogText("Stripe refund clawback failed customer=%s charge=%s ip=%s err=%q", customerId, chargeId, callerIp, err.Error()))
		return
	}
	logger.LogInfo(ctx, common.LogText("Stripe refund processed customer=%s charge=%s refunded=%.2f", customerId, chargeId, refundedCents/100.0))
}

func handleStripeDisputeCreated(ctx context.Context, event stripe.Event, callerIp string) {
	customerId := event.GetObjectValue("customer")
	disputeId := event.GetObjectValue("id")
	chargeId := event.GetObjectValue("charge")
	reason := event.GetObjectValue("reason")
	if customerId == "" && chargeId == "" {
		return
	}
	frozenUserId, err := model.FreezeAccountOnStripeDispute(customerId, disputeId, reason)
	if err != nil {
		logger.LogError(ctx, common.LogText("Stripe dispute freeze failed customer=%s dispute=%s ip=%s err=%q", customerId, disputeId, callerIp, err.Error()))
		return
	}
	logger.LogWarn(ctx, common.LogText("Stripe dispute froze user=%d customer=%s dispute=%s reason=%s", frozenUserId, customerId, disputeId, reason))
}
