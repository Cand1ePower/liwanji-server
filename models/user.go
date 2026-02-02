package models

import "time"

// User 用户表：管理账号与登录信息
type User struct {
	// ID: 用户唯一标识 (主键，自增)
	ID uint `json:"id" gorm:"primaryKey"`

	// 核心账号信息
	Email    string `json:"email" gorm:"uniqueIndex;size:128"` // 邮箱作为登录账号
	Password string `json:"-"`                                 // 密码哈希 (json:"-" 表示永远不返回给前端)

	// 用户资料
	Nickname string `json:"nickname" gorm:"size:64"`
	Avatar   string `json:"avatar"`
	Gender   string `json:"gender" gorm:"size:16"`   // 性别：男、女等
	Age      int    `json:"age"`                     // 年龄，0表示未设置
	MBTI     string `json:"mbti" gorm:"size:16"`     // MBTI类型：INTJ、ENFP等
	IsPro    bool   `json:"is_pro"`                  // 是否是付费会员

	// 系统审计
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
