package models

import (
	"time"
)

// LogEntry 飞行日记表
type LogEntry struct {
	// === 1. 身份锚点 ===
	// UUID: 日记的全球唯一ID
	UUID string `json:"uuid" gorm:"primaryKey;size:64"`

	// UserID: 归属人 (0 = 游客/未登录)
	UserID uint `json:"user_id" gorm:"index"`

	// DeviceID: 来源设备 (用于游客数据找回)
	DeviceID string `json:"device_id" gorm:"index;size:64"`

	// === 2. 核心指标 (明文) ===
	StartTime int64  `json:"start_time" gorm:"index"`
	Duration  int    `json:"duration"`
	Mode      string `json:"mode" gorm:"size:32"`
	Score     int    `json:"score"`
	City      string `json:"city" gorm:"size:64"`

	// === 3. 隐私载荷 (加密) ===
	EncNotes   string `json:"enc_notes"`
	EncLat     string `json:"enc_lat"`
	EncLng     string `json:"enc_lng"`
	EncAddress string `json:"enc_address"`
	EncItems   string `json:"enc_items"`

	// === 4. 未来扩展 (万能口袋) ===
	// MetaJSON: 存天气、机型、软件版本等非核心数据的 JSON 字符串
	MetaJSON string `json:"meta_json"`

	// === 5. 系统审计 ===
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
