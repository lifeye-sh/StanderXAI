package model

import (
	"errors"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// IncreaseUserBonusQuota atomically credits both total wallet quota and bonus
// quota, enforcing the same MaxWalletQuota ceiling as top-ups.
func IncreaseUserBonusQuota(userId int, bonusDelta int) error {
	if bonusDelta < 0 {
		return errors.New("bonus quota cannot be negative")
	}
	if bonusDelta == 0 {
		return nil
	}
	if err := common.ValidateWalletQuota(bonusDelta); err != nil {
		return err
	}
	result := DB.Model(&User{}).
		Where("id = ? AND quota <= ?", userId, common.MaxWalletQuota-bonusDelta).
		Updates(map[string]any{
			"quota":       gorm.Expr("quota + ?", bonusDelta),
			"bonus_quota": gorm.Expr("bonus_quota + ?", bonusDelta),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		var count int64
		if err := DB.Model(&User{}).Where("id = ?", userId).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return gorm.ErrRecordNotFound
		}
		return ErrWalletQuotaLimitExceeded
	}
	if cacheErr := cacheIncrUserQuota(userId, int64(bonusDelta)); cacheErr != nil {
		common.SysLog(common.LogText("failed to increase user bonus quota cache: %s", cacheErr.Error()))
	}
	return nil
}

// ConsumeUserBonusSplit allocates a settled wallet deduction against
// bonus_quota first and paid balance second ("bonus-first consumption").
// Note: users.quota itself has already been adjusted by BillingSession; this
// function updates users.bonus_quota and returns (paidConsumed, bonusConsumed).
func ConsumeUserBonusSplit(billingUserId int, settledQuota int) (paidQuota int64, bonusQuota int64) {
	if settledQuota <= 0 || billingUserId <= 0 {
		return 0, 0
	}
	total := int64(settledQuota)
	var consumedBonus int64
	err := DB.Transaction(func(tx *gorm.DB) error {
		var current User
		if err := lockForUpdate(tx).Select("id", "bonus_quota").First(&current, billingUserId).Error; err != nil {
			return err
		}
		availBonus := max(int64(0), current.BonusQuota)
		consumedBonus = min(total, availBonus)
		if consumedBonus > 0 {
			return tx.Model(&User{}).
				Where("id = ?", billingUserId).
				Update("bonus_quota", current.BonusQuota-consumedBonus).Error
		}
		return nil
	})
	if err != nil {
		common.SysLog(common.LogText("failed to split bonus quota for user %d: %s", billingUserId, err.Error()))
		return total, 0
	}
	return total - consumedBonus, consumedBonus
}

// RefundUserBonusSplit reverses a previous wallet deduction using the
// "paid-first refund" invariant: real paid balance is restored first (which
// requires no bonus_quota increment because users.quota is already refunded),
// and only the remainder restores users.bonus_quota.
func RefundUserBonusSplit(billingUserId int, refundQuota int, originalPaid int64, originalBonus int64) (refundedPaid int64, refundedBonus int64) {
	if refundQuota <= 0 || billingUserId <= 0 {
		return 0, 0
	}
	totalRefund := int64(refundQuota)
	refundedPaid = min(totalRefund, max(int64(0), originalPaid))
	remaining := totalRefund - refundedPaid
	refundedBonus = min(remaining, max(int64(0), originalBonus))
	if refundedBonus > 0 {
		if err := DB.Model(&User{}).
			Where("id = ?", billingUserId).
			Update("bonus_quota", gorm.Expr("bonus_quota + ?", refundedBonus)).Error; err != nil {
			common.SysLog(common.LogText("failed to restore bonus quota on refund for user %d: %s", billingUserId, err.Error()))
		}
	}
	return refundedPaid, refundedBonus
}
