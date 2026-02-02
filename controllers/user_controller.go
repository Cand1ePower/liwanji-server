package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"go_flight/models"
)

// updateUserRequest 更新用户信息请求
type updateUserRequest struct {
	Nickname string `json:"nickname"`
	Gender   string `json:"gender"`
	Age      int    `json:"age"`
	MBTI     string `json:"mbti"`
	UserID   uint   `json:"user_id"` // 开发阶段：允许从请求体中获取 user_id
}

// UpdateUser handles POST /api/user/update.
func UpdateUser(c *gin.Context) {
	// #region agent log
	writeUserDebugLog("run1", "H1", "controllers/user_controller.go:22", "update user entry", map[string]interface{}{
		"path":       c.Request.URL.Path,
		"method":     c.Request.Method,
		"authHeader": c.GetHeader("Authorization"),
		"allHeaders": c.Request.Header,
	})
	// #endregion

	// 1. 绑定请求数据
	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// #region agent log
		writeUserDebugLog("run1", "H1", "controllers/user_controller.go:58", "bind failed", map[string]interface{}{
			"error": err.Error(),
		})
		// #endregion
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "invalid request body: " + err.Error(),
		})
		return
	}

	// 2. 从 Authorization header 或请求体中获取 user_id
	// 开发阶段：优先从 Authorization header 获取，如果没有则从请求体获取
	var userID uint
	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))

	// #region agent log
	writeUserDebugLog("run1", "H1", "controllers/user_controller.go:70", "check auth header", map[string]interface{}{
		"authHeader":    authHeader,
		"isEmpty":       authHeader == "",
		"requestUserID": req.UserID,
	})
	// #endregion

	// 处理 Authorization header（非空且格式正确）
	if authHeader != "" {
		// 解析 Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			token := strings.TrimSpace(parts[1])
			if token != "" {
				// 如果 token 是纯数字，直接作为 user_id 使用
				if _, err := fmt.Sscanf(token, "%d", &userID); err == nil {
					// 成功从 token 中提取 user_id
					// #region agent log
					writeUserDebugLog("run1", "H1", "controllers/user_controller.go:85", "extracted user_id from token", map[string]interface{}{
						"userID": userID,
					})
					// #endregion
				} else {
					// token 不是数字，使用默认值 1（开发阶段）
					userID = 1
					// #region agent log
					writeUserDebugLog("run1", "H1", "controllers/user_controller.go:92", "using default user_id", map[string]interface{}{
						"userID": userID,
					})
					// #endregion
				}
			}
		}
	}

	// 如果从 header 中没有获取到 user_id，尝试从请求体中获取
	if userID == 0 {
		if req.UserID > 0 {
			userID = req.UserID
			// #region agent log
			writeUserDebugLog("run1", "H1", "controllers/user_controller.go:103", "using user_id from request body", map[string]interface{}{
				"userID": userID,
			})
			// #endregion
		} else {
			// 开发阶段：如果没有提供 user_id，使用默认值 1（仅用于开发测试）
			// 生产环境应该返回错误
			userID = 1
			// #region agent log
			writeUserDebugLog("run1", "H1", "controllers/user_controller.go:112", "using default user_id (dev mode)", map[string]interface{}{
				"authHeader":    authHeader,
				"requestUserID": req.UserID,
				"defaultUserID": userID,
			})
			// #endregion
		}
	}

	// 3. 查询用户是否存在
	var user models.User
	result := models.DB.First(&user, userID)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "user not found",
		})
		return
	}

	// 4. 更新用户信息（只更新提供的字段）
	// 使用 Select 明确指定要更新的字段，避免零值问题
	updateFields := []string{}
	updates := make(map[string]interface{})

	if req.Nickname != "" {
		updateFields = append(updateFields, "nickname")
		updates["nickname"] = req.Nickname
	}
	if req.Gender != "" {
		updateFields = append(updateFields, "gender")
		updates["gender"] = req.Gender
	}
	// age 字段：始终更新（包括 0，表示清除年龄）
	// 使用 Select 确保即使值为 0 也能更新
	updateFields = append(updateFields, "age")
	updates["age"] = req.Age
	if req.MBTI != "" {
		updateFields = append(updateFields, "mbti")
		updates["mbti"] = req.MBTI
	}

	// 5. 执行更新
	if len(updates) > 0 {
		// 使用 Select 明确指定要更新的字段，确保零值也能更新
		if err := models.DB.Model(&user).Select(updateFields).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "failed to update user: " + err.Error(),
			})
			return
		}
	}

	// 6. 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": gin.H{},
	})
}

// #region agent log
type userDebugLog struct {
	SessionID   string                 `json:"sessionId"`
	RunID       string                 `json:"runId"`
	Hypothesis  string                 `json:"hypothesisId"`
	Location    string                 `json:"location"`
	Message     string                 `json:"message"`
	Data        map[string]interface{} `json:"data"`
	TimestampMS int64                  `json:"timestamp"`
}

func writeUserDebugLog(runID, hypothesisID, location, message string, data map[string]interface{}) {
	cwd, _ := os.Getwd()
	logDir := filepath.Join(cwd, ".cursor")
	_ = os.MkdirAll(logDir, 0755)
	logPath := filepath.Join(logDir, "debug.log")

	entry := userDebugLog{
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
