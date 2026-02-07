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

// sendCodeRequest 发送验证码请求
type sendCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// SendCode handles POST /api/auth/send_code.
// 生成并发送邮件验证码
func SendCode(c *gin.Context) {
	var req sendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "invalid email format",
		})
		return
	}

	// 检查邮箱是否已注册
	var existingUser models.User
	result := models.DB.Where("email = ?", req.Email).First(&existingUser)
	if result.Error == nil {
		// 邮箱已存在
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "该邮箱已注册，请直接登录或找回密码",
		})
		return
	}

	// 1. 生成6位随机数字验证码
	code := utils.GenerateRandomCode(6)
	captchaID := utils.GenerateUUID()

	// 2. 保存验证码到数据库（5分钟过期）
	captcha := models.Captcha{
		CaptchaID: captchaID,
		Answer:    code,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}

	if err := models.DB.Create(&captcha).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to save captcha",
		})
		return
	}

	// 3. 发送邮件验证码
	if err := utils.SendVerificationEmail(req.Email, code); err != nil {
		// 发送失败时删除刚创建的验证码记录
		models.DB.Delete(&captcha)
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to send email: " + err.Error(),
		})
		return
	}

	// 4. 清理过期验证码（异步）
	go cleanupExpiredCaptchas()

	// 5. 返回验证码ID（不返回验证码内容）
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "verification code sent to email",
		"data": gin.H{
			"captcha_id": captchaID,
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
	Nickname  string `json:"nickname"`                          // 可选的用户名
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

	// 生成昵称：如果用户提供了昵称则使用，否则使用默认 Pilot_ + 邮箱前缀
	emailPrefix := strings.Split(req.Email, "@")[0]
	nickname := req.Nickname
	if nickname == "" {
		nickname = fmt.Sprintf("Pilot_%s", emailPrefix)
	}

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

// SendResetCode handles POST /api/auth/send_reset_code.
// 发送密码重置验证码
func SendResetCode(c *gin.Context) {
	var req sendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "invalid email format",
		})
		return
	}

	// 检查邮箱是否存在（必须已注册）
	var user models.User
	result := models.DB.Where("email = ?", req.Email).First(&user)
	if result.Error != nil {
		// 邮箱不存在
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "该邮箱未注册",
		})
		return
	}

	// 生成6位随机数字验证码
	code := utils.GenerateRandomCode(6)
	resetCodeID := utils.GenerateUUID()

	// 保存验证码到数据库（5分钟过期）
	captcha := models.Captcha{
		CaptchaID: resetCodeID,
		Answer:    code,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}

	if err := models.DB.Create(&captcha).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to save reset code",
		})
		return
	}

	// 发送密码重置邮件
	if err := utils.SendPasswordResetEmail(req.Email, code); err != nil {
		// 发送失败时删除刚创建的验证码记录
		models.DB.Delete(&captcha)
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to send email: " + err.Error(),
		})
		return
	}

	// 清理过期验证码（异步）
	go cleanupExpiredCaptchas()

	// 返回重置码ID
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "reset code sent to email",
		"data": gin.H{
			"reset_code_id": resetCodeID,
		},
	})
}

// resetPasswordRequest 重置密码请求
type resetPasswordRequest struct {
	Email       string `json:"email" binding:"required,email"`
	ResetCodeID string `json:"reset_code_id" binding:"required"`
	Code        string `json:"code" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=4"`
}

// ResetPassword handles POST/api/auth/reset_password.
// 重置密码
func ResetPassword(c *gin.Context) {
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "invalid request: " + err.Error(),
		})
		return
	}

	// 验证重置码
	var captcha models.Captcha
	result := models.DB.Where("captcha_id = ? AND expires_at > ?", req.ResetCodeID, time.Now()).First(&captcha)
	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "重置码无效或已过期",
		})
		return
	}

	// 验证答案（不区分大小写）
	if !strings.EqualFold(strings.TrimSpace(captcha.Answer), strings.TrimSpace(req.Code)) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "验证码错误",
		})
		return
	}

	// 验证成功后删除验证码（一次性使用）
	models.DB.Delete(&captcha)

	// 查找用户
	var user models.User
	result = models.DB.Where("email = ?", req.Email).First(&user)
	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "用户不存在",
		})
		return
	}

	// 使用 bcrypt 对新密码进行哈希加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to hash password",
		})
		return
	}

	// 更新密码
	user.Password = string(hashedPassword)
	if err := models.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "failed to update password",
		})
		return
	}

	// 成功返回
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "密码重置成功",
	})
}

// #endregion
