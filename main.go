package main

import (
	"log"
	"os"
	"path/filepath"

	"go_flight/models"
	"go_flight/routers"
	"go_flight/utils"

	"gopkg.in/yaml.v3"
)

// Config 配置文件结构
type Config struct {
	SMTP struct {
		Host     string `yaml:"host"`
		Port     string `yaml:"port"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
		FromName string `yaml:"from_name"`
	} `yaml:"smtp"`
}

// loadEmailConfig 加载邮件配置
// 使用可执行文件所在目录拼接路径，兼容 Systemd 等工作目录不固定的运行环境
func loadEmailConfig() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	configPath := filepath.Join(filepath.Dir(exePath), "config.yaml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return err
	}

	utils.GlobalEmailConfig = &utils.EmailConfig{
		Host:     cfg.SMTP.Host,
		Port:     cfg.SMTP.Port,
		Username: cfg.SMTP.Username,
		Password: cfg.SMTP.Password,
		FromName: cfg.SMTP.FromName,
	}

	log.Println("Email config loaded successfully")
	return nil
}

func main() {
	if err := models.InitDB(); err != nil {
		log.Fatalf("failed to init db: %v", err)
	}

	// 加载邮件配置
	if err := loadEmailConfig(); err != nil {
		log.Printf("Warning: failed to load email config: %v (email features disabled)", err)
	}

	r := routers.SetupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
