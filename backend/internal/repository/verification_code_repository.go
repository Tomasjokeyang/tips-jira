package repository

import (
	"time"
	"tips-jira/internal/model"

	"gorm.io/gorm"
)

type VerificationCodeRepository struct {
	db *gorm.DB
}

func NewVerificationCodeRepository(db *gorm.DB) *VerificationCodeRepository {
	return &VerificationCodeRepository{db: db}
}

// Create 创建验证码
func (r *VerificationCodeRepository) Create(code *model.VerificationCode) error {
	return r.db.Create(code).Error
}

// GetValidCode 获取有效的验证码
func (r *VerificationCodeRepository) GetValidCode(email, code, codeType string) (*model.VerificationCode, error) {
	var verificationCode model.VerificationCode
	err := r.db.Where("email = ? AND code = ? AND type = ? AND used = ?", email, code, codeType, false).
		Order("created_at DESC").
		First(&verificationCode).Error
	return &verificationCode, err
}

// MarkAsUsed 标记验证码为已使用
func (r *VerificationCodeRepository) MarkAsUsed(id uint) error {
	return r.db.Model(&model.VerificationCode{}).Where("id = ?", id).Update("used", true).Error
}

// IsRateLimited 检查是否限流
func (r *VerificationCodeRepository) IsRateLimited(email string, duration time.Duration) bool {
	var count int64
	r.db.Model(&model.VerificationCode{}).
		Where("email = ? AND created_at > ?", email, time.Now().Add(-duration)).
		Count(&count)
	return count > 0
}

// CleanExpiredCodes 清理过期的验证码
func (r *VerificationCodeRepository) CleanExpiredCodes() error {
	return r.db.Where("expires_at < ? OR used = ?", time.Now(), true).Delete(&model.VerificationCode{}).Error
}
