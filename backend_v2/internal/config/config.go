package config

import (
	"log"
	"os"
	"strconv"
)

// Config 應用程式全域配置結構
type Config struct {
	// --- Server ---
	APIPort string // API 伺服器監聽 Port，預設 8087

	// --- Database ---
	DBUser string // MySQL 使用者名稱
	DBPass string // MySQL 密碼
	DBHost string // MySQL 主機位址
	DBPort string // MySQL 連接埠
	DBName string // MySQL 資料庫名稱

	// --- File System ---
	DataDir      string // 資料根目錄 (Docker Volume 掛載點)
	FontsDir     string // 字體目錄      = DataDir/fonts
	LayoutsDir   string // Layout 目錄   = DataDir/layouts
	ESLModelsDir string // ESL 型號目錄  = DataDir/esl_models
	FirmwareDir  string // 韌體目錄      = DataDir/firmware
	LogsDir      string // 日誌目錄      = DataDir/logs

	// --- Logging ---
	LogLevel string // 日誌等級: debug / info / warn / error

	// --- WebSocket ---
	WSWriteTimeout int // WS 寫入 Timeout (秒)，預設 10
	WSReadTimeout  int // WS 讀取 Timeout (秒)，預設 60
	WSPingInterval int // WS Ping 間隔 (秒)，預設 30

	// --- Render Engine ---
	RenderCacheSize int // Layout 渲染快取數量上限，預設 32
}

// LoadConfig 從環境變數讀取配置，未設定則使用預設值
func LoadConfig() *Config {
	dataDir := getEnv("DATA_DIR", "./data")

	cfg := &Config{
		// Server
		APIPort: getEnv("API_PORT", "8087"),

		// Database
		DBUser: getEnv("DB_USER", "root"),
		DBPass: getEnv("DB_PASS", "root"),
		DBHost: getEnv("DB_HOST", "127.0.0.1"),
		DBPort: getEnv("DB_PORT", "3306"),
		DBName: getEnv("DB_NAME", "esl_db"),

		// File System
		DataDir:      dataDir,
		FontsDir:     getEnv("FONTS_DIR", dataDir+"/fonts"),
		LayoutsDir:   getEnv("LAYOUTS_DIR", dataDir+"/layouts"),
		ESLModelsDir: getEnv("ESL_MODELS_DIR", dataDir+"/esl_models"),
		FirmwareDir:  getEnv("FIRMWARE_DIR", dataDir+"/firmware"),
		LogsDir:      getEnv("LOGS_DIR", dataDir+"/logs"),

		// Logging
		LogLevel: getEnv("LOG_LEVEL", "info"),

		// WebSocket
		WSWriteTimeout: getEnvInt("WS_WRITE_TIMEOUT", 10),
		WSReadTimeout:  getEnvInt("WS_READ_TIMEOUT", 60),
		WSPingInterval: getEnvInt("WS_PING_INTERVAL", 30),

		// Render Engine
		RenderCacheSize: getEnvInt("RENDER_CACHE_SIZE", 32),
	}

	cfg.ensureDirectories()
	cfg.validate()

	return cfg
}

// DSN 回傳 GORM 使用的 MySQL DSN 字串
func (c *Config) DSN() string {
	return c.DBUser + ":" + c.DBPass +
		"@tcp(" + c.DBHost + ":" + c.DBPort + ")/" +
		c.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"
}

// ensureDirectories 確保所有必要目錄存在（不存在則建立）
func (c *Config) ensureDirectories() {
	dirs := []string{
		c.FontsDir,
		c.LayoutsDir,
		c.ESLModelsDir,
		c.FirmwareDir,
		c.LogsDir,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("[Config] 無法建立目錄 %s: %v", dir, err)
		}
	}
}

// validate 驗證必要欄位
func (c *Config) validate() {
	if c.DBUser == "" || c.DBHost == "" || c.DBName == "" {
		log.Fatal("[Config] DB_USER、DB_HOST、DB_NAME 為必填項目")
	}
	validLogLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLogLevels[c.LogLevel] {
		log.Printf("[Config] 無效的 LOG_LEVEL=%q，已回退至 info", c.LogLevel)
		c.LogLevel = "info"
	}
}

// --- 工具函式 ---

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
		log.Printf("[Config] 環境變數 %s 非整數，使用預設值 %d", key, fallback)
	}
	return fallback
}
