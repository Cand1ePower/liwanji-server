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
	"gorm.io/gorm"

	"go_flight/models"
	"go_flight/utils"
)

// uploadLogRequest 定义前端传来的 JSON 结构 (Schema 3.0)
// 必须与前端 common/db.js 中的 payload 字段一一对应
type uploadLogRequest struct {
	UUID      string `json:"uuid" binding:"required"`
	UserID    uint   `json:"user_id"`
	DeviceID  string `json:"device_id" binding:"required"`
	StartTime int64  `json:"start_time"` // 注意：前端改名叫 start_time 了
	Duration  int    `json:"duration"`
	Mode      string `json:"mode"`
	Score     int    `json:"score"`
	City      string `json:"city"` // 注意：前端改名叫 city 了

	// 加密隐私载荷
	EncNotes   string `json:"enc_notes"` // 原 material_note_enc
	EncLat     string `json:"enc_lat"`   // 原 exact_lat_enc
	EncLng     string `json:"enc_lng"`
	EncAddress string `json:"enc_address"`
	EncItems   string `json:"enc_items"` // 原 toys_detail_enc

	// 扩展字段
	MetaJSON string `json:"meta_json"`
}

// UploadLog handles POST /api/log/upload.
func UploadLog(c *gin.Context) {
	var req uploadLogRequest
	// 1. 绑定并校验 JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		writeDebugLog("run1", "H1", "controllers/log_controller.go:40", "bind failed", map[string]interface{}{
			"error": err.Error(),
		})
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "invalid request body: " + err.Error(),
		})
		return
	}

	// 2. 从服务端 IP 获取城市信息（如果客户端未提供）
	city := req.City
	if city == "" || city == "Unknown" {
		// 获取客户端 IP
		clientIP := c.ClientIP()

		// 尝试从 IP 获取城市
		region := utils.GetCityByIP(clientIP)
		var parsedCity string
		if region != "" {
			parsedCity = utils.ParseCityName(region)
		}

		// Debug: Local IP fallback
		if parsedCity == "" && (strings.HasPrefix(clientIP, "192.168.") || strings.HasPrefix(clientIP, "127.") || clientIP == "::1") {
			parsedCity = "本地测试"
		}

		city = parsedCity

		// --- DEBUG CITY LOGIC START ---
		fmt.Println("--- DEBUG CITY LOGIC ---")
		fmt.Printf("1. Client IP: %s\n", clientIP)
		fmt.Printf("2. IP2Region Result: %s\n", region)
		fmt.Printf("3. Parsed City: %s\n", parsedCity)
		fmt.Printf("4. Final City Var: %s\n", city)
		fmt.Println("------------------------")
		// --- DEBUG CITY LOGIC END ---

		// 记录 IP 定位信息到日志
		writeDebugLog("run1", "H2", "controllers/log_controller.go:55", "ip location", map[string]interface{}{
			"clientIP": clientIP,
			"region":   region,
			"city":     city,
		})
	}

	// 3. 映射到数据库模型 (LogEntry)
	entry := models.LogEntry{
		UUID:      req.UUID,
		UserID:    req.UserID, // 核心新增：记录是哪个用户的
		DeviceID:  req.DeviceID,
		StartTime: req.StartTime,
		Duration:  req.Duration,
		Mode:      req.Mode,
		Score:     req.Score,
		City:      city, // 使用服务端定位的城市或客户端提供的城市

		// 隐私字段
		EncNotes:   req.EncNotes,
		EncLat:     req.EncLat,
		EncLng:     req.EncLng,
		EncAddress: req.EncAddress,
		EncItems:   req.EncItems,

		// 扩展字段
		MetaJSON: req.MetaJSON,
	}

	fmt.Printf("--- DEBUG FINAL DB OBJECT ---\nCity Field: %s\n-----------------------------\n", entry.City)

	writeDebugLog("run1", "H2", "controllers/log_controller.go:90", "before save", map[string]interface{}{
		"uuid":      req.UUID,
		"user_id":   req.UserID,
		"device_id": req.DeviceID,
		"city":      city,
	})

	// 4. 检查是否存在 (Upsert 逻辑)
	var existingEntry models.LogEntry
	result := models.DB.Where("uuid = ?", req.UUID).First(&existingEntry)

	var tx *gorm.DB
	if result.Error == nil {
		// --- 记录已存在，执行更新 ---
		writeDebugLog("run1", "H3", "controllers/log_controller.go:101", "updating existing", map[string]interface{}{
			"uuid": req.UUID,
		})
		// 使用 Updates 更新所有字段
		tx = models.DB.Model(&existingEntry).Updates(&entry)
	} else {
		// --- 记录不存在，执行插入 ---
		writeDebugLog("run1", "H3", "controllers/log_controller.go:107", "creating new", map[string]interface{}{
			"uuid": req.UUID,
		})
		tx = models.DB.Create(&entry)
	}

	// 5. 处理数据库错误
	if err := tx.Error; err != nil {
		writeDebugLog("run1", "H2", "controllers/log_controller.go:114", "save failed", map[string]interface{}{
			"uuid":  req.UUID,
			"error": err.Error(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to save log",
		})
		return
	}

	// 6. 成功响应
	writeDebugLog("run1", "H3", "controllers/log_controller.go:124", "save success", map[string]interface{}{
		"uuid":         req.UUID,
		"rowsAffected": tx.RowsAffected,
		"city":         city,
	})

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
	})
}

// #region agent log (保留原有日志工具)
type debugLog struct {
	SessionID   string                 `json:"sessionId"`
	RunID       string                 `json:"runId"`
	Hypothesis  string                 `json:"hypothesisId"`
	Location    string                 `json:"location"`
	Message     string                 `json:"message"`
	Data        map[string]interface{} `json:"data"`
	TimestampMS int64                  `json:"timestamp"`
}

func writeDebugLog(runID, hypothesisID, location, message string, data map[string]interface{}) {
	cwd, _ := os.Getwd()
	logDir := filepath.Join(cwd, ".cursor")
	_ = os.MkdirAll(logDir, 0755)
	logPath := filepath.Join(logDir, "debug.log")

	entry := debugLog{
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

// GetGlobalLogs handles GET /api/log/list
// 支持两种模式：
// 1. 如果提供了 user_id 和 device_id：返回该用户的所有日志（包括隐私字段）
// 2. 如果未提供参数：返回全球最新的 50 条飞行记录（仅公开数据）
func GetGlobalLogs(c *gin.Context) {
	// 获取查询参数
	userIDStr := c.Query("user_id")
	deviceID := c.Query("device_id")

	var logs []models.LogEntry
	var result *gorm.DB

	type logLocation struct {
		CityName string  `json:"cityName"`
		Lat      float64 `json:"lat"`
		Lng      float64 `json:"lng"`
		Address  string  `json:"address"`
	}

	type logListItem struct {
		ID              string                 `json:"id"`
		UUID            string                 `json:"uuid"`
		UserID          uint                   `json:"userId"`
		Nickname        string                 `json:"nickname"`
		StartTime       int64                  `json:"startTime"`
		DurationSeconds int                    `json:"durationSeconds"`
		Mode            string                 `json:"mode"`
		Score           int                    `json:"score"`
		City            string                 `json:"city"`
		Location        logLocation            `json:"location"`
		Notes           string                 `json:"notes"`
		Toys            string                 `json:"toys"`
		Meta            map[string]interface{} `json:"meta"`
		IsSynced        int                    `json:"is_synced"`
	}

	// 如果提供了 user_id 和 device_id，返回该用户的所有日志
	if userIDStr != "" && deviceID != "" {
		var userID uint
		if _, err := fmt.Sscanf(userIDStr, "%d", &userID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  "invalid user_id parameter",
			})
			return
		}

		// 查询该用户的所有日志（包括隐私字段）
		result = models.DB.Where("user_id = ? AND device_id = ?", userID, deviceID).
			Order("start_time desc").
			Find(&logs)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "failed to fetch logs",
			})
			return
		}

		// 获取用户昵称
		nickname := ""
		var user models.User
		if err := models.DB.Select("nickname").Where("id = ?", userID).First(&user).Error; err == nil {
			nickname = user.Nickname
		}

		// 返回前端期望结构（camelCase 字段）
		items := make([]logListItem, 0, len(logs))
		for _, log := range logs {
			items = append(items, logListItem{
				ID:              log.UUID,
				UUID:            log.UUID,
				UserID:          log.UserID,
				Nickname:        nickname,
				StartTime:       log.StartTime,
				DurationSeconds: log.Duration,
				Mode:            log.Mode,
				Score:           log.Score,
				City:            log.City,
				Location: logLocation{
					CityName: log.City,
					Lat:      0,
					Lng:      0,
					Address:  "",
				},
				Notes:    log.EncNotes,
				Toys:     log.EncItems,
				Meta:     map[string]interface{}{},
				IsSynced: 1,
			})
		}

		// 返回完整数据（包括隐私字段）
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "success",
			"data": items,
		})
		return
	}

	// 如果没有提供参数，返回全球最新的 50 条飞行记录（仅公开数据）
	// 查询逻辑：
	// 1. Select: 只查公开字段，绝对不查 EncNotes, EncLat 等隐私字段
	// 2. Order: 按开始时间倒序 (最新的在前面)
	// 3. Limit: 限制返回 50 条，防止数据量太大
	result = models.DB.Select("uuid, user_id, device_id, start_time, duration, mode, score, city, created_at").
		Where("enc_lat != ?", "1"). // 隐私过滤：不返回 enc_lat 为 "1" 的记录
		Order("start_time desc").
		Limit(50).
		Find(&logs)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to fetch logs",
		})
		return
	}

	// 组装公开数据并补充昵称
	userIDSet := make(map[uint]struct{})
	for _, log := range logs {
		if log.UserID > 0 {
			userIDSet[log.UserID] = struct{}{}
		}
	}

	userIDs := make([]uint, 0, len(userIDSet))
	for id := range userIDSet {
		userIDs = append(userIDs, id)
	}

	nicknameMap := map[uint]string{}
	if len(userIDs) > 0 {
		var users []models.User
		if err := models.DB.Select("id, nickname").Where("id IN ?", userIDs).Find(&users).Error; err == nil {
			for _, user := range users {
				nicknameMap[user.ID] = user.Nickname
			}
		}
	}

	publicData := make([]gin.H, 0, len(logs))
	for _, log := range logs {
		publicData = append(publicData, gin.H{
			"uuid":       log.UUID,
			"user_id":    log.UserID,
			"nickname":   nicknameMap[log.UserID],
			"device_id":  log.DeviceID,
			"start_time": log.StartTime,
			"duration":   log.Duration,
			"mode":       log.Mode,
			"score":      log.Score,
			"city":       log.City,
			"created_at": log.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": publicData,
	})
}

// deleteLogRequest 删除日志请求
type deleteLogRequest struct {
	UUID string `json:"uuid" binding:"required"`
}

// DeleteLog handles POST /api/log/delete.
func DeleteLog(c *gin.Context) {
	// 1. 绑定请求数据
	var req deleteLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeDebugLog("run1", "H1", "controllers/log_controller.go:200", "delete bind failed", map[string]interface{}{
			"error": err.Error(),
		})
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "invalid request body: " + err.Error(),
		})
		return
	}

	// 打印请求载荷
	fmt.Printf("[Delete Log] Request payload: uuid=%s\n", req.UUID)

	// 2. 从 Authorization header 中提取 user_id
	// 暂时简化处理：从 token 中提取 user_id（实际应该验证 token 有效性）
	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	var userID uint

	// 处理 Authorization header（非空且格式正确）
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			token := strings.TrimSpace(parts[1])
			if token != "" {
				// 如果 token 是纯数字，直接作为 user_id 使用
				if _, err := fmt.Sscanf(token, "%d", &userID); err != nil {
					// token 不是数字，使用默认值 1（开发阶段）
					userID = 1
				}
			}
		}
	}

	// 如果从 header 中没有获取到 user_id，使用默认值 1（开发阶段）
	// 生产环境应该返回 401 错误
	if userID == 0 {
		userID = 1
	}

	// 3. 查询记录是否存在
	var entry models.LogEntry
	result := models.DB.Where("uuid = ?", req.UUID).First(&entry)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"code": 404,
				"msg":  "log not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to query log",
		})
		return
	}

	// 4. 验证权限：只有记录的创建者才能删除
	if entry.UserID != userID {
		writeDebugLog("run1", "H2", "controllers/log_controller.go:251", "permission denied", map[string]interface{}{
			"uuid":          req.UUID,
			"requestUserID": userID,
			"entryUserID":   entry.UserID,
		})
		c.JSON(http.StatusForbidden, gin.H{
			"code": 403,
			"msg":  "permission denied: you can only delete your own logs",
		})
		return
	}

	// 5. 删除记录
	if err := models.DB.Delete(&entry).Error; err != nil {
		writeDebugLog("run1", "H2", "controllers/log_controller.go:262", "delete failed", map[string]interface{}{
			"uuid":  req.UUID,
			"error": err.Error(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to delete log",
		})
		return
	}

	writeDebugLog("run1", "H3", "controllers/log_controller.go:271", "delete success", map[string]interface{}{
		"uuid":   req.UUID,
		"userID": userID,
	})

	// 6. 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": gin.H{},
	})
}

// #endregion
