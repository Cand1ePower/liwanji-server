package models

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB is the global database handle.
var DB *gorm.DB

// InitDB bootstraps the SQLite database and runs migrations.
func InitDB() error {
	if DB != nil {
		return nil
	}

	// 1. 确保数据目录存在
	if err := os.MkdirAll("data", 0755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	// 2. 连接数据库
	dbPath := filepath.Join("data", "app.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		// 将日志级别设为 Warn：record not found（Info 级别）不再打印噪音日志
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	// 3. 核心修改：同时迁移 LogEntry、User、Captcha、RegisterLimit、AppVersion 表
	// 这一步会自动在数据库里创建相应的表
	if err := db.AutoMigrate(&LogEntry{}, &User{}, &Captcha{}, &RegisterLimit{}, &AppVersion{}); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	DB = db

	// 保留你原有的调试日志逻辑
	writeDBDebugLog("run1", "H4", "models/db.go:34", "db init success", map[string]interface{}{
		"dbPath": dbPath,
	})
	return nil
}

// #region agent log (保留你原有的调试日志工具)
type dbDebugLog struct {
	SessionID   string                 `json:"sessionId"`
	RunID       string                 `json:"runId"`
	Hypothesis  string                 `json:"hypothesisId"`
	Location    string                 `json:"location"`
	Message     string                 `json:"message"`
	Data        map[string]interface{} `json:"data"`
	TimestampMS int64                  `json:"timestamp"`
}

func writeDBDebugLog(runID, hypothesisID, location, message string, data map[string]interface{}) {
	cwd, _ := os.Getwd()
	logDir := filepath.Join(cwd, ".cursor")
	_ = os.MkdirAll(logDir, 0755)
	logPath := filepath.Join(logDir, "debug.log")

	entry := dbDebugLog{
		SessionID:   "debug-session",
		RunID:       runID,
		Hypothesis:  hypothesisID,
		Location:    location,
		Message:     message,
		Data:        data,
		TimestampMS: time.Now().UnixMilli(),
	}

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	_ = json.NewEncoder(f).Encode(entry)
}

// #endregion
