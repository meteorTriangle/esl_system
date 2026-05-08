package config

import (
	"fmt"
	"log"
	"os"

	"esl-backend/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	// DSN: user:password@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local
	// For now, using default values which can be overridden using environment variables
	dbUser := getEnv("DB_USER", "root")
	dbPass := getEnv("DB_PASS", "root")
	dbHost := getEnv("DB_HOST", "127.0.0.1")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "esl_db")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPass, dbHost, dbPort, dbName)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	DB = database
	log.Println("Database connection successfully opened")

	// 執行自動遷移，建立或是更新資料表 Schema
	err = DB.AutoMigrate(
		&models.Gateway{},
		&models.Tag{},
		&models.DiscountPattern{},
		&models.Product{},
		&models.Template{},
	)
	if err != nil {
		log.Printf("Failed to auto migrate database: %v", err)
	} else {
		log.Println("Database auto migration successfully completed")
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}
