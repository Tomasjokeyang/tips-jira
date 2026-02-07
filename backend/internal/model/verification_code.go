package model

import "time"

// VerificationCode 邮箱验证码
type VerificationCode struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Email     string    `gorm:"size:255;not null;index" json:"email"`
	Code      string    `gorm:"size:10;not null" json:"code"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	Used      bool      `gorm:"default:false" json:"used"`
	Type      string    `gorm:"size:20;not null" json:"type"` // register, login
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}
