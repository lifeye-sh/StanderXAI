package controller

import (
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

func requireNotEnterpriseSeat(c *gin.Context) bool {
	if c.GetInt("account_type") == common.AccountTypeEnterpriseSeat {
		common.ApiErrorT(c, "Only enterprise administrator accounts can manage seats.")
		return false
	}
	return true
}

func ListEnterpriseSeats(c *gin.Context) {
	if !requireNotEnterpriseSeat(c) {
		return
	}
	adminUserId := c.GetInt("id")
	summary, err := model.GetEnterpriseSeatCapacity(adminUserId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	seats, err := model.ListEnterpriseSeats(adminUserId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{
		"summary": summary,
		"seats":   seats,
	})
}

func CreateEnterpriseSeat(c *gin.Context) {
	if !requireNotEnterpriseSeat(c) {
		return
	}
	adminUserId := c.GetInt("id")
	var req model.CreateEnterpriseSeatInput
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	seat, err := model.CreateEnterpriseSeat(adminUserId, req)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, seat.Id, "enterprise.seat_create", map[string]any{
		"seat_username": seat.Username,
		"quota_limit":   seat.SeatQuotaLimit,
	})
	common.ApiSuccess(c, seat)
}

func UpdateEnterpriseSeat(c *gin.Context) {
	if !requireNotEnterpriseSeat(c) {
		return
	}
	adminUserId := c.GetInt("id")
	seatId, err := strconv.Atoi(c.Param("id"))
	if err != nil || seatId <= 0 {
		common.ApiErrorT(c, "Invalid ID")
		return
	}
	var req model.UpdateEnterpriseSeatInput
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if err := model.UpdateEnterpriseSeat(adminUserId, seatId, req); err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, seatId, "enterprise.seat_update", map[string]any{
		"seat_id": seatId,
	})
	common.ApiSuccess(c, nil)
}

func DeleteEnterpriseSeat(c *gin.Context) {
	if !requireNotEnterpriseSeat(c) {
		return
	}
	adminUserId := c.GetInt("id")
	seatId, err := strconv.Atoi(c.Param("id"))
	if err != nil || seatId <= 0 {
		common.ApiErrorT(c, "Invalid ID")
		return
	}
	if err := model.DeleteEnterpriseSeat(adminUserId, seatId); err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, seatId, "enterprise.seat_delete", map[string]any{
		"seat_id": seatId,
	})
	common.ApiSuccess(c, nil)
}

func GetEnterpriseLogs(c *gin.Context) {
	if !requireNotEnterpriseSeat(c) {
		return
	}
	adminUserId := c.GetInt("id")
	pageInfo := common.GetPageQuery(c)
	filter := logFilterFromQuery(c, false)
	startTimestamp, err := limitLogTimeRange(filter.StartTimestamp, filter.EndTimestamp)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	filter.StartTimestamp = startTimestamp
	seatUserId, _ := strconv.Atoi(c.Query("seat_user_id"))

	logs, total, err := model.GetEnterpriseLogs(adminUserId, seatUserId, filter, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(logs)
	common.ApiSuccess(c, pageInfo)
}

func GetEnterpriseUsageSummary(c *gin.Context) {
	if !requireNotEnterpriseSeat(c) {
		return
	}
	adminUserId := c.GetInt("id")
	startTs, _ := strconv.ParseInt(c.Query("start_timestamp"), 10, 64)
	endTs, _ := strconv.ParseInt(c.Query("end_timestamp"), 10, 64)
	if startTs == 0 {
		limited, err := limitLogTimeRange(0, endTs)
		if err == nil {
			startTs = limited
		}
	}
	rows, err := model.GetEnterpriseSeatUsageSummary(adminUserId, startTs, endTs)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, rows)
}

type UpdateBillingProfileRequest struct {
	CompanyName           *string  `json:"company_name"`
	TaxId                 *string  `json:"tax_id"`
	AutoRechargeEnabled   *bool    `json:"auto_recharge_enabled"`
	AutoRechargeThreshold *int64   `json:"auto_recharge_threshold"`
	AutoRechargeAmountUSD *float64 `json:"auto_recharge_amount_usd"`
}

func UpdateUserBillingProfile(c *gin.Context) {
	if !requireNotEnterpriseSeat(c) {
		return
	}
	userId := c.GetInt("id")
	var req UpdateBillingProfileRequest
	if err := common.DecodeJson(c.Request.Body, &req); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	updates := map[string]any{}
	if req.CompanyName != nil {
		cn := strings.TrimSpace(*req.CompanyName)
		if len(cn) > 128 {
			cn = cn[:128]
		}
		updates["company_name"] = cn
	}
	if req.TaxId != nil {
		tid := strings.TrimSpace(*req.TaxId)
		if len(tid) > 64 {
			tid = tid[:64]
		}
		updates["tax_id"] = tid
	}
	if req.AutoRechargeEnabled != nil {
		updates["auto_recharge_enabled"] = *req.AutoRechargeEnabled
	}
	if req.AutoRechargeThreshold != nil {
		if *req.AutoRechargeThreshold < 0 {
			common.ApiErrorT(c, "Auto-recharge threshold cannot be negative")
			return
		}
		updates["auto_recharge_threshold"] = *req.AutoRechargeThreshold
	}
	if req.AutoRechargeAmountUSD != nil {
		if *req.AutoRechargeAmountUSD < 0 || *req.AutoRechargeAmountUSD > 10000 {
			common.ApiErrorT(c, "Auto-recharge amount must be between 0 and 10000 USD")
			return
		}
		updates["auto_recharge_amount_usd"] = *req.AutoRechargeAmountUSD
	}
	if len(updates) > 0 {
		if err := model.DB.Model(&model.User{}).Where("id = ?", userId).Updates(updates).Error; err != nil {
			common.ApiError(c, err)
			return
		}
		_ = model.PublishUserAuthCache(userId)
	}
	common.ApiSuccess(c, nil)
}
