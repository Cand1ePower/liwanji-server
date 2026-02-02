package models

import "time"

// Captcha 验证码表：存储图片验证码的ID和答案
type Captcha struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CaptchaID string    `json:"captcha_id" gorm:"uniqueIndex;size:64"` // 验证码唯一ID
	Answer    string    `json:"-" gorm:"size:16"`                      // 验证码答案（不返回给前端）
	ExpiresAt time.Time `json:"expires_at"`                            // 过期时间（5分钟）
	CreatedAt time.Time `json:"created_at"`
}

// RegisterLimit IP注册限制表：记录每个IP的注册次数
type RegisterLimit struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	IP        string    `json:"ip" gorm:"index;size:64"` // IP地址
	Count     int       `json:"count"`                    // 注册次数
	ResetAt   time.Time `json:"reset_at"`                 // 重置时间（1小时后）
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}


