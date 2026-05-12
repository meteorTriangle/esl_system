package config

import (
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ConnectDB 建立 MySQL 連線並回傳 *gorm.DB 實例。
// V2 不使用全域變數，由 main.go 持有並注入至各 Repository。
// Schema 管理改由 golang-migrate 處理，此處不執行 AutoMigrate。
func ConnectDB(cfg *Config) *gorm.DB {
	logLevel := logger.Info
	if cfg.LogLevel == "warn" || cfg.LogLevel == "error" {
		logLevel = logger.Warn
	}

	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		log.Fatalf("[DB] 連線失敗: %v", err)
	}

	// 設定連線池
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("[DB] 取得 sql.DB 失敗: %v", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	// 驗證連線
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("[DB] Ping 失敗: %v", err)
	}

	log.Printf("[DB] 連線成功 → %s:%s/%s", cfg.DBHost, cfg.DBPort, cfg.DBName)
	return db
}
