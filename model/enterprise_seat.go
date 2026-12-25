package model

import (
	"errors"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/types"
	"gorm.io/gorm"
)

var (
	ErrSeatQuotaLimitExceeded     = errors.New("seat period quota limit exceeded")
	ErrEnterpriseSeatCapacityFull = common.NewMessage("All purchased enterprise seats are currently in use. Add more seats to invite additional members.")
	ErrNotEnterpriseAdmin         = common.NewMessage("Only enterprise administrator accounts can manage seats.")
	ErrSeatNotFound               = common.NewMessage("Enterprise seat member not found.")
)

type EnterpriseSeatDTO struct {
	Id             int    `json:"id"`
	Username       string `json:"username"`
	DisplayName    string `json:"display_name"`
	Email          string `json:"email"`
	Status         int    `json:"status"`
	SeatQuotaLimit int64  `json:"seat_quota_limit"`
	SeatPeriodUsed int64  `json:"seat_period_used"`
	UsedQuota      int    `json:"used_quota"`
	RequestCount   int    `json:"request_count"`
	CreatedAt      int64  `json:"created_at"`
	LastLoginAt    int64  `json:"last_login_at"`
}

type EnterpriseSeatCapacitySummary struct {
	AccountType          int               `json:"account_type"`
	SeatCapacity         int               `json:"seat_capacity"`
	ActiveSeats          int               `json:"active_seats"`
	TotalSeats           int               `json:"total_seats"`
	Subscription         *UserSubscription `json:"subscription,omitempty"`
	Plan                 *SubscriptionPlan `json:"plan,omitempty"`
	StripeSubscriptionId string            `json:"stripe_subscription_id,omitempty"`
}

type CreateEnterpriseSeatInput struct {
	Username       string `json:"username"`
	DisplayName    string `json:"display_name"`
	Email          string `json:"email"`
	Password       string `json:"password"`
	SeatQuotaLimit int64  `json:"seat_quota_limit"`
}

type UpdateEnterpriseSeatInput struct {
	DisplayName    *string `json:"display_name"`
	Status         *int    `json:"status"`
	SeatQuotaLimit *int64  `json:"seat_quota_limit"`
	Password       *string `json:"password"`
}

func getActiveEnterpriseSeatSubTx(tx *gorm.DB, adminUserId int) (*UserSubscription, *SubscriptionPlan, error) {
	if tx == nil {
		tx = DB
	}
	now := common.GetTimestamp()
	var subs []UserSubscription
	if err := tx.Where("user_id = ? AND status = ? AND end_time > ?", adminUserId, "active", now).
		Order("seat_quantity desc, end_time desc, id desc").
		Find(&subs).Error; err != nil {
		return nil, nil, err
	}
	for i := range subs {
		plan, err := getSubscriptionPlanByIdTx(tx, subs[i].PlanId)
		if err != nil || plan == nil {
			continue
		}
		if plan.PlanType == SubscriptionPlanTypeEnterpriseSeat || subs[i].SeatQuantity > 1 {
			return &subs[i], plan, nil
		}
	}
	return nil, nil, nil
}

func GetEnterpriseSeatCapacity(adminUserId int) (*EnterpriseSeatCapacitySummary, error) {
	var user User
	if err := DB.Select("id", "account_type").First(&user, adminUserId).Error; err != nil {
		return nil, err
	}
	sub, plan, err := getActiveEnterpriseSeatSubTx(DB, adminUserId)
	if err != nil {
		return nil, err
	}
	var activeCount, totalCount int64
	if err := DB.Model(&User{}).Where("parent_user_id = ? AND account_type = ?", adminUserId, common.AccountTypeEnterpriseSeat).Count(&totalCount).Error; err != nil {
		return nil, err
	}
	if err := DB.Model(&User{}).Where("parent_user_id = ? AND account_type = ? AND status = ?", adminUserId, common.AccountTypeEnterpriseSeat, common.UserStatusEnabled).Count(&activeCount).Error; err != nil {
		return nil, err
	}
	capacity := 0
	stripeSubId := ""
	if sub != nil {
		capacity = max(1, sub.SeatQuantity)
		stripeSubId = sub.StripeSubscriptionId
	}
	return &EnterpriseSeatCapacitySummary{
		AccountType:          user.AccountType,
		SeatCapacity:         capacity,
		ActiveSeats:          int(activeCount),
		TotalSeats:           int(totalCount),
		Subscription:         sub,
		Plan:                 plan,
		StripeSubscriptionId: stripeSubId,
	}, nil
}

func ListEnterpriseSeats(adminUserId int) ([]EnterpriseSeatDTO, error) {
	var seats []User
	if err := DB.Where("parent_user_id = ? AND account_type = ?", adminUserId, common.AccountTypeEnterpriseSeat).
		Order("id desc").
		Find(&seats).Error; err != nil {
		return nil, err
	}
	res := make([]EnterpriseSeatDTO, 0, len(seats))
	for _, s := range seats {
		res = append(res, EnterpriseSeatDTO{
			Id:             s.Id,
			Username:       s.Username,
			DisplayName:    s.DisplayName,
			Email:          s.Email,
			Status:         s.Status,
			SeatQuotaLimit: s.SeatQuotaLimit,
			SeatPeriodUsed: s.SeatPeriodUsed,
			UsedQuota:      s.UsedQuota,
			RequestCount:   s.RequestCount,
			CreatedAt:      s.CreatedAt,
			LastLoginAt:    s.LastLoginAt,
		})
	}
	return res, nil
}

func CreateEnterpriseSeat(adminUserId int, input CreateEnterpriseSeatInput) (*EnterpriseSeatDTO, error) {
	username := strings.TrimSpace(input.Username)
	email := NormalizeEmail(input.Email)
	password := input.Password
	if username == "" || len(username) > UserNameMaxLength {
		return nil, common.NewMessage("Username must be between 1 and 20 characters")
	}
	if len(password) < 8 || len(password) > 128 {
		return nil, common.NewMessage("Password length must be between 8 and 128 characters")
	}
	if input.SeatQuotaLimit < 0 {
		return nil, common.NewMessage("Seat quota limit cannot be negative")
	}
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		displayName = username
	}
	if len(displayName) > 20 {
		displayName = displayName[:20]
	}

	var seat User
	err := DB.Transaction(func(tx *gorm.DB) error {
		var admin User
		if err := lockForUpdate(tx).First(&admin, adminUserId).Error; err != nil {
			return err
		}
		if admin.AccountType == common.AccountTypeEnterpriseSeat {
			return ErrNotEnterpriseAdmin
		}
		sub, _, err := getActiveEnterpriseSeatSubTx(tx, adminUserId)
		if err != nil {
			return err
		}
		if sub == nil || sub.SeatQuantity <= 0 {
			return common.NewMessage("Purchase an active enterprise seat subscription plan first.")
		}
		// Admin occupies 1 seat or seats represent member slots? In Mode B per-seat SaaS,
		// if an admin buys N seats, up to N active seat sub-accounts (or N-1 if counting admin)
		// can be provisioned; allowing up to SeatQuantity active seats matches purchased seat slots cleanly.
		var activeSeats int64
		if err := tx.Model(&User{}).
			Where("parent_user_id = ? AND account_type = ? AND status = ?", adminUserId, common.AccountTypeEnterpriseSeat, common.UserStatusEnabled).
			Count(&activeSeats).Error; err != nil {
			return err
		}
		if int(activeSeats) >= sub.SeatQuantity {
			return ErrEnterpriseSeatCapacityFull
		}
		if admin.AccountType != common.AccountTypeEnterpriseAdmin {
			if err := tx.Model(&User{}).Where("id = ?", adminUserId).Update("account_type", common.AccountTypeEnterpriseAdmin).Error; err != nil {
				return err
			}
		}

		var existingCount int64
		if err := tx.Unscoped().Model(&User{}).Where("username = ?", username).Count(&existingCount).Error; err != nil {
			return err
		}
		if existingCount > 0 {
			return common.NewMessage("Username already exists")
		}
		if email != "" {
			if err := ensureEmailAvailableWithTx(tx, email, 0); err != nil {
				return common.NewMessage("Email address is already in use")
			}
		}
		hashedPassword, err := common.HashAccountPassword(password)
		if err != nil {
			return err
		}
		seat = User{
			Username:       username,
			Password:       hashedPassword,
			DisplayName:    displayName,
			Email:          email,
			Role:           common.RoleCommonUser,
			Status:         common.UserStatusEnabled,
			Group:          admin.Group,
			AccountType:    common.AccountTypeEnterpriseSeat,
			ParentUserId:   adminUserId,
			SeatQuotaLimit: input.SeatQuotaLimit,
			AffCode:        common.GetRandomString(6),
		}
		return tx.Create(&seat).Error
	})
	if err != nil {
		return nil, err
	}
	_ = PublishUserAuthCache(adminUserId)
	return &EnterpriseSeatDTO{
		Id:             seat.Id,
		Username:       seat.Username,
		DisplayName:    seat.DisplayName,
		Email:          seat.Email,
		Status:         seat.Status,
		SeatQuotaLimit: seat.SeatQuotaLimit,
		CreatedAt:      seat.CreatedAt,
	}, nil
}

func UpdateEnterpriseSeat(adminUserId int, seatId int, input UpdateEnterpriseSeatInput) error {
	if seatId <= 0 || adminUserId <= 0 {
		return ErrSeatNotFound
	}
	var authChanged bool
	err := DB.Transaction(func(tx *gorm.DB) error {
		var admin User
		if err := lockForUpdate(tx).First(&admin, adminUserId).Error; err != nil {
			return err
		}
		var seat User
		if err := lockForUpdate(tx).Where("id = ? AND parent_user_id = ? AND account_type = ?", seatId, adminUserId, common.AccountTypeEnterpriseSeat).First(&seat).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrSeatNotFound
			}
			return err
		}
		updates := map[string]any{}
		if input.DisplayName != nil {
			dn := strings.TrimSpace(*input.DisplayName)
			if len(dn) > 20 {
				dn = dn[:20]
			}
			updates["display_name"] = dn
		}
		if input.SeatQuotaLimit != nil {
			if *input.SeatQuotaLimit < 0 {
				return common.NewMessage("Seat quota limit cannot be negative")
			}
			updates["seat_quota_limit"] = *input.SeatQuotaLimit
		}
		if input.Status != nil && *input.Status != seat.Status {
			if *input.Status != common.UserStatusEnabled && *input.Status != common.UserStatusDisabled {
				return common.NewMessage("Invalid status")
			}
			if *input.Status == common.UserStatusEnabled {
				sub, _, err := getActiveEnterpriseSeatSubTx(tx, adminUserId)
				if err != nil {
					return err
				}
				if sub == nil {
					return common.NewMessage("No active enterprise seat subscription found")
				}
				var activeSeats int64
				if err := tx.Model(&User{}).
					Where("parent_user_id = ? AND account_type = ? AND status = ?", adminUserId, common.AccountTypeEnterpriseSeat, common.UserStatusEnabled).
					Count(&activeSeats).Error; err != nil {
					return err
				}
				if int(activeSeats) >= sub.SeatQuantity {
					return ErrEnterpriseSeatCapacityFull
				}
			}
			updates["status"] = *input.Status
			authChanged = true
		}
		if input.Password != nil && strings.TrimSpace(*input.Password) != "" {
			pw := *input.Password
			if len(pw) < 8 || len(pw) > 128 {
				return common.NewMessage("Password length must be between 8 and 128 characters")
			}
			hashed, err := common.HashAccountPassword(pw)
			if err != nil {
				return err
			}
			updates["password"] = hashed
			authChanged = true
		}
		if len(updates) == 0 {
			return nil
		}
		if authChanged {
			if _, err := IncrementUserAuthVersionWithTx(tx, seat.Id); err != nil {
				return err
			}
		}
		return tx.Model(&User{}).Where("id = ?", seat.Id).Updates(updates).Error
	})
	if err != nil {
		return err
	}
	if authChanged {
		_, _ = RevokeAllUserSessions(seatId, "enterprise_admin_seat_update")
	}
	return PublishUserAuthCache(seatId)
}

func DeleteEnterpriseSeat(adminUserId int, seatId int) error {
	var seat User
	if err := DB.Where("id = ? AND parent_user_id = ? AND account_type = ?", seatId, adminUserId, common.AccountTypeEnterpriseSeat).First(&seat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSeatNotFound
		}
		return err
	}
	_, err := seat.Delete()
	return err
}

// ReserveEnterpriseSeatQuota enforces the optional per-seat period quota limit
// before charging the parent enterprise admin's shared subscription/wallet pool.
func ReserveEnterpriseSeatQuota(seatUserId int, preQuota int) error {
	if seatUserId <= 0 || preQuota <= 0 {
		return nil
	}
	result := DB.Model(&User{}).
		Where("id = ? AND account_type = ? AND (seat_quota_limit <= 0 OR seat_period_used + ? <= seat_quota_limit)",
			seatUserId, common.AccountTypeEnterpriseSeat, preQuota).
		Update("seat_period_used", gorm.Expr("seat_period_used + ?", preQuota))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		var seat User
		if err := DB.Select("id", "account_type", "seat_quota_limit", "seat_period_used").First(&seat, seatUserId).Error; err != nil {
			return err
		}
		if seat.AccountType != common.AccountTypeEnterpriseSeat {
			return nil
		}
		return ErrSeatQuotaLimitExceeded
	}
	return nil
}

// AdjustEnterpriseSeatQuota reconciles actual vs pre-consumed seat period usage.
func AdjustEnterpriseSeatQuota(seatUserId int, delta int) {
	if seatUserId <= 0 || delta == 0 {
		return
	}
	if delta > 0 {
		_ = DB.Model(&User{}).
			Where("id = ?", seatUserId).
			Update("seat_period_used", gorm.Expr("seat_period_used + ?", delta)).Error
		return
	}
	// Prevent seat_period_used from going negative on refunds.
	_ = DB.Transaction(func(tx *gorm.DB) error {
		var seat User
		if err := lockForUpdate(tx).Select("id", "seat_period_used").First(&seat, seatUserId).Error; err != nil {
			return err
		}
		next := max(int64(0), seat.SeatPeriodUsed+int64(delta))
		return tx.Model(&User{}).Where("id = ?", seatUserId).Update("seat_period_used", next).Error
	})
}

// GetEnterpriseLogs queries LOG_DB (including ClickHouse) directly by
// billing_user_id with zero cross-database JOINs, hiding platform upstream costs.
func GetEnterpriseLogs(adminUserId int, seatUserId int, filter LogFilter, startIdx int, num int) ([]*Log, int64, error) {
	tx := LOG_DB.Model(&Log{}).Where("logs.billing_user_id = ?", adminUserId)
	if seatUserId > 0 {
		tx = tx.Where("logs.user_id = ?", seatUserId)
	}
	var err error
	tx, err = filter.apply(tx)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	order := "logs.created_at desc, logs.id desc"
	if common.UsingLogDatabase(common.DatabaseTypeClickHouse) {
		order = clickHouseLogOrder("logs.")
	}
	var logs []*Log
	if err := tx.Order(order).Limit(num).Offset(startIdx).Find(&logs).Error; err != nil {
		return nil, 0, err
	}
	formatUserLogs(logs, startIdx)
	return logs, total, nil
}

type EnterpriseSeatUsageRow struct {
	UserId      int    `json:"user_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	IsAdmin     bool   `json:"is_admin"`
	RequestCnt  int64  `json:"request_count"`
	TokenUsed   int64  `json:"token_used"`
	QuotaUsed   int64  `json:"quota_used"`
}

func GetEnterpriseSeatUsageSummary(adminUserId int, startTime int64, endTime int64) ([]EnterpriseSeatUsageRow, error) {
	var rawRows []struct {
		UserID    int   `gorm:"column:user_id"`
		Count     int64 `gorm:"column:count"`
		TokenUsed int64 `gorm:"column:token_used"`
		Quota     int64 `gorm:"column:quota"`
	}
	query := DB.Table("quota_data").
		Select("user_id, SUM(count) AS count, SUM(token_used) AS token_used, SUM(quota) AS quota").
		Where("billing_user_id = ?", adminUserId)
	if startTime > 0 {
		query = query.Where("created_at >= ?", startTime)
	}
	if endTime > 0 {
		query = query.Where("created_at <= ?", endTime)
	}
	if err := query.Group("user_id").Order("quota DESC").Scan(&rawRows).Error; err != nil {
		return nil, err
	}
	userIDSet := types.NewSet[int]()
	userIDSet.Add(adminUserId)
	for _, r := range rawRows {
		if r.UserID > 0 {
			userIDSet.Add(r.UserID)
		}
	}
	var users []User
	_ = DB.Select("id", "username", "display_name").Where("id IN ?", userIDSet.Items()).Find(&users).Error
	userMap := make(map[int]User, len(users))
	for _, u := range users {
		userMap[u.Id] = u
	}
	result := make([]EnterpriseSeatUsageRow, 0, len(rawRows))
	for _, r := range rawRows {
		u := userMap[r.UserID]
		result = append(result, EnterpriseSeatUsageRow{
			UserId:      r.UserID,
			Username:    u.Username,
			DisplayName: u.DisplayName,
			IsAdmin:     r.UserID == adminUserId,
			RequestCnt:  r.Count,
			TokenUsed:   r.TokenUsed,
			QuotaUsed:   r.Quota,
		})
	}
	return result, nil
}

// RenewStripeSubscriptionByInvoice extends an active Stripe subscription cycle
// idempotently when Stripe emits invoice.paid for subscription_cycle, resetting
// shared pool usage and all child seat period counters.
func RenewStripeSubscriptionByInvoice(stripeSubId string, invoiceId string, invoicePdf string, periodEndUnix int64, seatQty int, moneyUSD float64, taxUSD float64, feeUSD float64) error {
	stripeSubId = strings.TrimSpace(stripeSubId)
	invoiceId = strings.TrimSpace(invoiceId)
	if stripeSubId == "" || invoiceId == "" {
		return errors.New("missing stripe subscription or invoice id")
	}
	tradeNo := "stripe_inv_" + invoiceId
	return DB.Transaction(func(tx *gorm.DB) error {
		var existing TopUp
		if err := tx.Where("trade_no = ?", tradeNo).First(&existing).Error; err == nil {
			return nil // already processed idempotently
		}
		var sub UserSubscription
		if err := lockForUpdate(tx).
			Where("stripe_subscription_id = ?", stripeSubId).
			Order("id desc").
			First(&sub).Error; err != nil {
			return err
		}
		plan, err := getSubscriptionPlanByIdTx(tx, sub.PlanId)
		if err != nil {
			return err
		}
		qty := sub.SeatQuantity
		if seatQty > 0 {
			qty = seatQty
		}
		newEnd := periodEndUnix
		if newEnd <= sub.EndTime {
			endCalc, calcErr := calcPlanEndTime(time.Now(), plan)
			if calcErr == nil {
				newEnd = endCalc
			}
		}
		sub.SeatQuantity = max(1, qty)
		sub.AmountTotal = plan.EffectiveQuotaForSeats(sub.SeatQuantity)
		sub.AmountUsed = 0
		sub.Status = "active"
		sub.EndTime = newEnd
		sub.UpdatedAt = common.GetTimestamp()
		if err := tx.Save(&sub).Error; err != nil {
			return err
		}
		// Reset child seat period counters for the new cycle
		if err := tx.Model(&User{}).
			Where("parent_user_id = ? AND account_type = ?", sub.UserId, common.AccountTypeEnterpriseSeat).
			Update("seat_period_used", 0).Error; err != nil {
			return err
		}
		now := common.GetTimestamp()
		topUp := &TopUp{
			UserId:          sub.UserId,
			Amount:          0,
			Money:           moneyUSD,
			TaxAmount:       taxUSD,
			GatewayFee:      feeUSD,
			NetAmount:       max(0, moneyUSD-feeUSD),
			TradeNo:         tradeNo,
			PaymentMethod:   PaymentMethodStripe,
			PaymentProvider: PaymentProviderStripe,
			StripeInvoiceId: invoiceId,
			InvoicePdfUrl:   invoicePdf,
			CreateTime:      now,
			CompleteTime:    now,
			Status:          common.TopUpStatusSuccess,
		}
		return tx.Create(topUp).Error
	})
}

// SyncStripeSubscriptionLifecycle updates seat capacity, cancellation flags, or
// terminal status on customer.subscription.updated / deleted events.
func SyncStripeSubscriptionLifecycle(stripeSubId string, stripeItemId string, newSeatQty int, stripeStatus string, cancelAtPeriodEnd bool, periodEndUnix int64) error {
	stripeSubId = strings.TrimSpace(stripeSubId)
	if stripeSubId == "" {
		return nil
	}
	return DB.Transaction(func(tx *gorm.DB) error {
		var sub UserSubscription
		if err := lockForUpdate(tx).
			Where("stripe_subscription_id = ?", stripeSubId).
			Order("id desc").
			First(&sub).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		plan, _ := getSubscriptionPlanByIdTx(tx, sub.PlanId)
		if stripeItemId != "" {
			sub.StripeItemId = stripeItemId
		}
		sub.CancelAtPeriodEnd = cancelAtPeriodEnd
		if periodEndUnix > sub.EndTime {
			sub.EndTime = periodEndUnix
		}
		if newSeatQty > 0 && newSeatQty != sub.SeatQuantity {
			oldQty := max(1, sub.SeatQuantity)
			sub.SeatQuantity = newSeatQty
			if plan != nil && newSeatQty > oldQty {
				// Immediate seat upgrade adds proportional/per-seat quota right away
				addedSeats := newSeatQty - oldQty
				perSeat := plan.PerSeatQuota
				if perSeat <= 0 {
					perSeat = plan.TotalAmount
				}
				if perSeat > 0 {
					sub.AmountTotal += int64(addedSeats) * perSeat
				}
			}
		}
		switch stripeStatus {
		case "active", "trialing":
			sub.Status = "active"
		case "past_due", "unpaid":
			sub.Status = "past_due"
		case "canceled", "incomplete_expired":
			sub.Status = "cancelled"
			_, _ = downgradeUserGroupForSubscriptionTx(tx, &sub, common.GetTimestamp())
		}
		sub.UpdatedAt = common.GetTimestamp()
		return tx.Save(&sub).Error
	})
}
