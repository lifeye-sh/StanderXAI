package service

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/pkg/prommetrics"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// ResolveBillingUserId returns the effective payer user ID for a request
// (the enterprise administrator for enterprise seats, or the caller themselves).
func ResolveBillingUserId(ctx *gin.Context, fallbackUserId int) int {
	if ctx != nil {
		if id := common.GetContextKeyInt(ctx, constant.ContextKeyBillingUserId); id > 0 {
			return id
		}
	}
	if fallbackUserId <= 0 {
		return 0
	}
	if userBase, err := model.GetUserCache(fallbackUserId); err == nil && userBase != nil {
		return userBase.BillingUserId()
	}
	return fallbackUserId
}

// CalculateUpstreamCostQuota computes the platform's real upstream procurement
// cost in quota units, stripped of downstream customer GroupRatio markups and
// scaled by the executing channel's CostRatio (default 1.0).
func CalculateUpstreamCostQuota(relayInfo *relaycommon.RelayInfo, downstreamQuota int, tieredResult *billingexpr.TieredResult) (int, *common.QuotaClamp) {
	if relayInfo == nil || relayInfo.ChannelMeta == nil || relayInfo.ChannelId <= 0 {
		return 0, nil
	}

	costRatio := 1.0
	if ch, err := model.CacheGetChannel(relayInfo.ChannelId); err == nil && ch != nil {
		costRatio = ch.EffectiveCostRatio()
	} else if chDB, dbErr := model.GetChannelById(relayInfo.ChannelId, false); dbErr == nil && chDB != nil {
		costRatio = chDB.EffectiveCostRatio()
	}
	if costRatio <= 0 {
		return 0, nil
	}

	var baseBeforeGroup decimal.Decimal
	switch {
	case tieredResult != nil:
		baseBeforeGroup = decimal.NewFromFloat(tieredResult.ActualQuotaBeforeGroup)
	case relayInfo.TieredBillingSnapshot != nil && relayInfo.TieredBillingSnapshot.BillingMode == "tiered_expr":
		baseBeforeGroup = decimal.NewFromFloat(relayInfo.TieredBillingSnapshot.EstimatedQuotaBeforeGroup)
	case relayInfo.PriceData.GroupRatioInfo.GroupRatio > 0 && downstreamQuota > 0:
		baseBeforeGroup = decimal.NewFromInt(int64(downstreamQuota)).
			Div(decimal.NewFromFloat(relayInfo.PriceData.GroupRatioInfo.GroupRatio))
	case relayInfo.PriceData.UsePrice && relayInfo.PriceData.ModelPrice > 0:
		applied := relayInfo.PriceData.ApplyOtherRatiosToFloat(relayInfo.PriceData.ModelPrice * common.QuotaPerUnit)
		baseBeforeGroup = decimal.NewFromFloat(applied)
	default:
		if downstreamQuota <= 0 {
			return 0, nil
		}
		baseBeforeGroup = decimal.NewFromInt(int64(downstreamQuota))
	}

	if baseBeforeGroup.LessThanOrEqual(decimal.Zero) {
		return 0, nil
	}
	upstreamDecimal := baseBeforeGroup.Mul(decimal.NewFromFloat(costRatio))
	return common.QuotaFromDecimalChecked(upstreamDecimal)
}

// DualLedgerSettlement holds the settled accounting breakdown for one request.
type DualLedgerSettlement struct {
	BillingUserId     int
	PaidQuota         int64
	BonusQuota        int64
	UpstreamCostQuota int64
}

// SettleDualLedgerAndCost computes the paid/bonus revenue split, records any
// enterprise seat period usage, and updates the executing channel's true
// upstream cost counter.
func SettleDualLedgerAndCost(ctx *gin.Context, relayInfo *relaycommon.RelayInfo, settledQuota int, tieredResult *billingexpr.TieredResult) DualLedgerSettlement {
	if relayInfo == nil {
		return DualLedgerSettlement{}
	}
	billingUserId := relayInfo.BillingUserId
	if billingUserId <= 0 {
		billingUserId = ResolveBillingUserId(ctx, relayInfo.UserId)
	}

	var paidQuota, bonusQuota int64
	if settledQuota > 0 {
		if relayInfo.BillingSource == BillingSourceSubscription {
			// Paid subscription consumption is recognized paid usage; admin-gifted
			// zero-price plans could be refined if needed, default paid.
			paidQuota = int64(settledQuota)
			bonusQuota = 0
		} else {
			paidQuota, bonusQuota = model.ConsumeUserBonusSplit(billingUserId, settledQuota)
		}
	}

	upstreamCost, clamp := CalculateUpstreamCostQuota(relayInfo, settledQuota, tieredResult)
	if clamp != nil {
		noteQuotaClamp(relayInfo, clamp)
	}
	if upstreamCost > 0 && relayInfo.ChannelMeta != nil && relayInfo.ChannelId > 0 {
		model.UpdateChannelUsedCostQuota(relayInfo.ChannelId, upstreamCost)
	}
	prommetrics.ObserveDualLedger(paidQuota, bonusQuota, int64(max(0, upstreamCost)))

	return DualLedgerSettlement{
		BillingUserId:     billingUserId,
		PaidQuota:         paidQuota,
		BonusQuota:        bonusQuota,
		UpstreamCostQuota: int64(max(0, upstreamCost)),
	}
}
