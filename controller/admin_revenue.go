package controller

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

func parseRevenueTimeWindow(c *gin.Context) (int64, int64) {
	now := time.Now().Unix()
	endTs, _ := strconv.ParseInt(c.Query("end_timestamp"), 10, 64)
	if endTs <= 0 {
		endTs = now
	}
	startTs, _ := strconv.ParseInt(c.Query("start_timestamp"), 10, 64)
	if startTs <= 0 {
		startTs = endTs - 30*24*3600
	}
	return startTs, endTs
}

func GetAdminRevenueDashboard(c *gin.Context) {
	startTs, endTs := parseRevenueTimeWindow(c)
	overview, err := model.GetPlatformRevenueOverview(startTs, endTs)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	trend, err := model.GetDailyRevenueTrend(startTs, endTs)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	channels, err := model.GetChannelProfitBreakdown(startTs, endTs)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	customers, err := model.GetCustomerProfitBreakdown(startTs, endTs, 50)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{
		"overview":  overview,
		"trend":     trend,
		"channels":  channels,
		"customers": customers,
	})
}

func ExportAdminRevenueCSV(c *gin.Context) {
	startTs, endTs := parseRevenueTimeWindow(c)
	trend, err := model.GetDailyRevenueTrend(startTs, endTs)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	filename := fmt.Sprintf("platform_revenue_%s_to_%s.csv",
		time.Unix(startTs, 0).UTC().Format("20060102"),
		time.Unix(endTs, 0).UTC().Format("20060102"),
	)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Status(http.StatusOK)

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{
		"Date_UTC",
		"Cash_Receipts_USD",
		"Tax_Collected_USD",
		"Gateway_Fees_USD",
		"Refunded_USD",
		"Recognized_Paid_Revenue_USD",
		"Bonus_Marketing_Cost_USD",
		"Upstream_COGS_USD",
		"Net_Gross_Profit_USD",
		"Gross_Margin_Pct",
	})
	for _, pt := range trend {
		_ = writer.Write([]string{
			pt.Date,
			fmt.Sprintf("%.4f", pt.CashReceiptsUSD),
			fmt.Sprintf("%.4f", pt.TaxUSD),
			fmt.Sprintf("%.4f", pt.GatewayFeeUSD),
			fmt.Sprintf("%.4f", pt.RefundedUSD),
			fmt.Sprintf("%.4f", pt.RecognizedPaidRevenueUSD),
			fmt.Sprintf("%.4f", pt.BonusMarketingCostUSD),
			fmt.Sprintf("%.4f", pt.UpstreamCostUSD),
			fmt.Sprintf("%.4f", pt.NetGrossProfitUSD),
			fmt.Sprintf("%.2f", pt.GrossMarginPct),
		})
	}
	writer.Flush()
}
