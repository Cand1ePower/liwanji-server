package models

import "time"

// AppVersion represents an app release for update checks.
type AppVersion struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Platform    string    `json:"platform" gorm:"index;size:32"`  // android/ios
	Version     string    `json:"version" gorm:"size:32"`          // 1.0.0
	BuildNumber int       `json:"build_number" gorm:"index"`       // 核心比较字段
	Content     string    `json:"content"`                         // 更新文案
	DownloadURL string    `json:"download_url" gorm:"size:512"`    // 下载地址
	IsForce     bool      `json:"is_force"`                        // 是否强制更新
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
