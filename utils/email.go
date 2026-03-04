package utils

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"
)

// loginAuth 实现 LOGIN 认证（兼容 163/网易邮箱 SSL 465 端口直连）
// 标准库 PlainAuth 在 TLS 直连场景下会被 163 拒绝，必须用 LOGIN 方式
type loginAuth struct {
	username, password string
}

func newLoginAuth(username, password string) smtp.Auth {
	return &loginAuth{username, password}
}

func (a *loginAuth) Start(_ *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if more {
		// 容错：统一转为小写并去掉末尾冒号，兼容服务器不同风格的挑战字符串
		// 例如 "Username:" / "username" / "Username" 均能正确匹配
		challenge := strings.ToLower(strings.TrimRight(string(fromServer), ":"))
		switch challenge {
		case "username":
			return []byte(a.username), nil
		case "password":
			return []byte(a.password), nil
		default:
			return nil, fmt.Errorf("unexpected server challenge: %s", fromServer)
		}
	}
	return nil, nil
}

// EmailConfig SMTP配置
type EmailConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	FromName string
}

// 全局邮件配置（由main.go初始化）
var GlobalEmailConfig *EmailConfig

// SendVerificationEmail 发送验证码邮件
func SendVerificationEmail(to, code string) error {
	if GlobalEmailConfig == nil {
		return fmt.Errorf("email config not initialized")
	}

	cfg := GlobalEmailConfig

	// 构建邮件内容
	from := fmt.Sprintf("%s <%s>", cfg.FromName, cfg.Username)
	subject := "【李万机】注册验证码"

	// HTML邮件模板
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<style>
		body { font-family: Arial, sans-serif; background-color: #f4f4f4; padding: 20px; }
		.container { max-width: 600px; margin: 0 auto; background: #fff; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
		.header { text-align: center; margin-bottom: 30px; }
		.header h1 { color: #4f46e5; margin: 0; }
		.code-box { background: #f8fafc; border: 2px dashed #4f46e5; border-radius: 8px; padding: 20px; text-align: center; margin: 20px 0; }
		.code { font-size: 32px; font-weight: 900; color: #4f46e5; letter-spacing: 8px; font-family: 'Courier New', monospace; }
		.tips { color: #666; font-size: 14px; margin-top: 20px; line-height: 1.6; }
		.footer { text-align: center; color: #999; font-size: 12px; margin-top: 30px; border-top: 1px solid #eee; padding-top: 20px; }
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h1>✈️ 李万机</h1>
			<p style="color: #666;">欢迎加入舰队</p>
		</div>
		
		<p>您好，</p>
		<p>您正在注册 <strong>李万机</strong> 账号，您的验证码为：</p>
		
		<div class="code-box">
			<div class="code">%s</div>
		</div>
		
		<div class="tips">
			<p>• 验证码有效期为 <strong>5分钟</strong>，请尽快完成注册</p>
			<p>• 如非本人操作，请忽略此邮件</p>
			<p>• 请勿将验证码告知他人</p>
		</div>
		
		<div class="footer">
			<p>此邮件由系统自动发送，请勿回复</p>
			<p>© 2026 Liwanjii. All rights reserved.</p>
		</div>
	</div>
</body>
</html>
`, code)

	// 构建邮件头
	message := fmt.Sprintf("From: %s\r\n", from)
	message += fmt.Sprintf("To: %s\r\n", to)
	message += fmt.Sprintf("Subject: %s\r\n", subject)
	message += "MIME-Version: 1.0\r\n"
	message += "Content-Type: text/html; charset=UTF-8\r\n"
	message += "\r\n"
	message += body

	// 认证信息（使用 LOGIN 方式，兼容 163 邮箱 SSL 465 端口直连）
	auth := newLoginAuth(cfg.Username, cfg.Password)

	// 连接地址
	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)

	// 使用TLS加密连接（163邮箱使用465端口需要TLS）
	tlsConfig := &tls.Config{
		ServerName: cfg.Host,
	}

	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("TLS连接失败: %v", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		return fmt.Errorf("SMTP客户端创建失败: %v", err)
	}
	defer client.Close()

	// 认证
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP认证失败: %v", err)
	}

	// 设置发件人
	if err := client.Mail(cfg.Username); err != nil {
		return fmt.Errorf("设置发件人失败: %v", err)
	}

	// 设置收件人
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("设置收件人失败: %v", err)
	}

	// 发送邮件内容
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("获取数据写入器失败: %v", err)
	}

	_, err = w.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("写入邮件内容失败: %v", err)
	}

	err = w.Close()
	if err != nil {
		return fmt.Errorf("关闭数据写入器失败: %v", err)
	}

	// 退出
	client.Quit()

	return nil
}

// SendPasswordResetEmail 发送密码重置验证码邮件
func SendPasswordResetEmail(to, code string) error {
	if GlobalEmailConfig == nil {
		return fmt.Errorf("email config not initialized")
	}

	cfg := GlobalEmailConfig

	// 构建邮件内容
	from := fmt.Sprintf("%s <%s>", cfg.FromName, cfg.Username)
	subject := "【李万机】密码重置验证码"

	// HTML邮件模板
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<style>
		body { font-family: Arial, sans-serif; background-color: #f4f4f4; padding: 20px; }
		.container { max-width: 600px; margin: 0 auto; background: #fff; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
		.header { text-align: center; margin-bottom: 30px; }
		.header h1 { color: #ef4444; margin: 0; }
		.code-box { background: #fef2f2; border: 2px dashed #ef4444; border-radius: 8px; padding: 20px; text-align: center; margin: 20px 0; }
		.code { font-size: 32px; font-weight: 900; color: #ef4444; letter-spacing: 8px; font-family: 'Courier New', monospace; }
		.tips { color: #666; font-size: 14px; margin-top: 20px; line-height: 1.6; }
		.footer { text-align: center; color: #999; font-size: 12px; margin-top: 30px; border-top: 1px solid #eee; padding-top: 20px; }
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h1>🔐 李万机</h1>
			<p style="color: #666;">密码重置请求</p>
		</div>
		
		<p>您好，</p>
		<p>您正在重置 <strong>李万机</strong> 账号密码，您的验证码为：</p>
		
		<div class="code-box">
			<div class="code">%s</div>
		</div>
		
		<div class="tips">
			<p>• 验证码有效期为 <strong>5分钟</strong>，请尽快完成重置</p>
			<p>• 如非本人操作，请立即修改密码并联系管理员</p>
			<p>• 请勿将验证码告知他人</p>
		</div>
		
		<div class="footer">
			<p>此邮件由系统自动发送，请勿回复</p>
			<p>© 2026 Liwanjii. All rights reserved.</p>
		</div>
	</div>
</body>
</html>
`, code)

	// 构建邮件头
	message := fmt.Sprintf("From: %s\r\n", from)
	message += fmt.Sprintf("To: %s\r\n", to)
	message += fmt.Sprintf("Subject: %s\r\n", subject)
	message += "MIME-Version: 1.0\r\n"
	message += "Content-Type: text/html; charset=UTF-8\r\n"
	message += "\r\n"
	message += body

	// 认证信息（使用 LOGIN 方式，兼容 163 邮箱 SSL 465 端口直连）
	auth := newLoginAuth(cfg.Username, cfg.Password)

	// 连接地址
	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)

	// 使用TLS加密连接
	tlsConfig := &tls.Config{
		ServerName: cfg.Host,
	}

	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("TLS连接失败: %v", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		return fmt.Errorf("SMTP客户端创建失败: %v", err)
	}
	defer client.Close()

	// 认证
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP认证失败: %v", err)
	}

	// 设置发件人
	if err := client.Mail(cfg.Username); err != nil {
		return fmt.Errorf("设置发件人失败: %v", err)
	}

	// 设置收件人
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("设置收件人失败: %v", err)
	}

	// 发送邮件内容
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("获取数据写入器失败: %v", err)
	}

	_, err = w.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("写入邮件内容失败: %v", err)
	}

	err = w.Close()
	if err != nil {
		return fmt.Errorf("关闭数据写入器失败: %v", err)
	}

	// 退出
	client.Quit()

	return nil
}
