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
	"golang.org/x/crypto/bcrypt"

	"go_flight/models"
	"go_flight/utils"
)

// SendCode handles POST /api/auth/send_code.
// 生成并返回图片验证码
func SendCode(c *gin.Context) {
	// 1. 生成图片验证码
	captchaID, imageBase64, answer, err := utils.GenerateCaptcha()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to generate captcha",
		})
		return
	}

	// 2. 保存验证码到数据库（5分钟过期）
	captcha := models.Captcha{
		CaptchaID: captchaID,
		Answer:    answer,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}

	if err := models.DB.Create(&captcha).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to save captcha",
		})
		return
	}

	// 3. 清理过期验证码（异步）
	go cleanupExpiredCaptchas()

	// 4. 返回验证码ID和图片（base64编码）
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": gin.H{
			"captcha_id": captchaID,
			"image":      "data:image/png;base64," + imageBase64, // 前端可以直接使用的data URI
		},
	})
}

// cleanupExpiredCaptchas 清理过期的验证码
func cleanupExpiredCaptchas() {
	models.DB.Where("expires_at < ?", time.Now()).Delete(&models.Captcha{})
}

// registerRequest 注册请求
type registerRequest struct {
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=4"` // 密码至少4个字符
	CaptchaID string `json:"captcha_id" binding:"required"`     // 验证码ID
	Answer    string `json:"answer" binding:"required"`         // 验证码答案
}

// Register handles POST /api/auth/register.
func Register(c *gin.Context) {
	// #region agent log
	writeAuthDebugLog("run1", "H1", "controllers/auth_controller.go:47", "register entry", map[string]interface{}{
		"path":   c.Request.URL.Path,
		"method": c.Request.Method,
	})
	// #endregion

	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// #region agent log
		writeAuthDebugLog("run1", "H1", "controllers/auth_controller.go:55", "register validation failed", map[string]interface{}{
			"error": err.Error(),
		})
		// #endregion
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "invalid request body: " + err.Error(),
		})
		return
	}

	// 1. 验证图片验证码（IP 注册限制已临时关闭，仅保留验证码校验）
	var captcha models.Captcha
	result := models.DB.Where("captcha_id = ? AND expires_at > ?", req.CaptchaID, time.Now()).First(&captcha)
	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "验证码无效或已过期",
		})
		return
	}

	// 验证答案（不区分大小写）
	if !strings.EqualFold(strings.TrimSpace(captcha.Answer), strings.TrimSpace(req.Answer)) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "验证码错误",
		})
		return
	}

	// 验证成功后删除验证码（一次性使用）
	models.DB.Delete(&captcha)

	// 检查邮箱是否已存在
	var existingUser models.User
	result = models.DB.Where("email = ?", req.Email).First(&existingUser)
	if result.Error == nil {
		// 用户已存在
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "该邮箱已被注册",
		})
		return
	}

	// 使用 bcrypt 对密码进行哈希加密（DefaultCost = 10）
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to hash password",
		})
		return
	}

	// 生成默认昵称：Pilot_ + 邮箱前缀（@之前的部分）
	emailPrefix := strings.Split(req.Email, "@")[0]
	nickname := fmt.Sprintf("Pilot_%s", emailPrefix)

	// 创建用户记录
	user := models.User{
		Email:    req.Email,
		Password: string(hashedPassword),
		Nickname: nickname,
	}

	if err := models.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to create user",
		})
		return
	}

	// 成功返回 UserID 和 Email（当前已不再记录 IP 注册次数）
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "注册成功",
		"data": gin.H{
			"user_id":  user.ID,
			"email":    user.Email,
			"nickname": user.Nickname,
		},
	})
}

// loginRequest 登录请求
type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Login handles POST /api/auth/login.
func Login(c *gin.Context) {
	// #region agent log
	writeAuthDebugLog("run1", "H2", "controllers/auth_controller.go:125", "login entry", map[string]interface{}{
		"path":   c.Request.URL.Path,
		"method": c.Request.Method,
	})
	// #endregion

	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// #region agent log
		writeAuthDebugLog("run1", "H2", "controllers/auth_controller.go:133", "login validation failed", map[string]interface{}{
			"error": err.Error(),
		})
		// #endregion
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "invalid request body: " + err.Error(),
		})
		return
	}

	// 根据 Email 查询用户
	var user models.User
	result := models.DB.Where("email = ?", req.Email).First(&user)
	if result.Error != nil {
		// 用户不存在
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "邮箱或密码错误",
		})
		return
	}

	// 使用 bcrypt 比对输入密码和数据库哈希
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		// 密码错误
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "邮箱或密码错误",
		})
		return
	}

	// 成功返回 UserID、Email 和 Nickname
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "登录成功",
		"data": gin.H{
			"user_id":    user.ID,
			"email":      user.Email,
			"nickname":   user.Nickname,
			"created_at": user.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	})
}

// #region agent log
type authDebugLog struct {
	SessionID   string                 `json:"sessionId"`
	RunID       string                 `json:"runId"`
	Hypothesis  string                 `json:"hypothesisId"`
	Location    string                 `json:"location"`
	Message     string                 `json:"message"`
	Data        map[string]interface{} `json:"data"`
	TimestampMS int64                  `json:"timestamp"`
}

func writeAuthDebugLog(runID, hypothesisID, location, message string, data map[string]interface{}) {
	cwd, _ := os.Getwd()
	logDir := filepath.Join(cwd, ".cursor")
	_ = os.MkdirAll(logDir, 0755)
	logPath := filepath.Join(logDir, "debug.log")

	entry := authDebugLog{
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

// checkIPRegisterLimit 检查IP注册限制（1小时内最多3次）
func checkIPRegisterLimit(ip string) error {
	var limit models.RegisterLimit
	result := models.DB.Where("ip = ?", ip).First(&limit)

	// 如果记录不存在，允许注册
	if result.Error != nil {
		return nil
	}

	// 如果超过1小时，重置计数
	if time.Now().After(limit.ResetAt) {
		limit.Count = 0
		limit.ResetAt = time.Now().Add(1 * time.Hour)
		models.DB.Save(&limit)
		return nil
	}

	// 检查是否超过限制
	if limit.Count >= 3 {
		return fmt.Errorf("该IP地址在1小时内已注册3次，请稍后再试")
	}

	return nil
}

// recordIPRegister 记录IP注册次数
func recordIPRegister(ip string) {
	var limit models.RegisterLimit
	result := models.DB.Where("ip = ?", ip).First(&limit)

	if result.Error != nil {
		// 创建新记录
		limit = models.RegisterLimit{
			IP:      ip,
			Count:   1,
			ResetAt: time.Now().Add(1 * time.Hour),
		}
		models.DB.Create(&limit)
	} else {
		// 更新现有记录
		if time.Now().After(limit.ResetAt) {
			// 超过1小时，重置
			limit.Count = 1
			limit.ResetAt = time.Now().Add(1 * time.Hour)
		} else {
			// 增加计数
			limit.Count++
		}
		models.DB.Save(&limit)
	}
}

// #endregion
