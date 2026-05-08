package main

import (
	"log"

	"esl-backend/internal/config"
	"esl-backend/internal/handler"
	"esl-backend/internal/repository/mysql"
	"esl-backend/internal/router"
	"esl-backend/internal/service"
)

func main() {
	// 1. 初始化環境與資料庫連接
	config.ConnectDB()

	// 2. 初始化 Template Service
	templateRepo := mysql.NewTemplateRepository(config.DB)
	templateService := service.NewTemplateService(templateRepo)
	handler.InitTemplateHandler(templateService)

	// 3. 設定路由
	r := router.SetupRouter()

	// 4. 啟動 HTTP 伺服器
	log.Println("Starting server on :8086")
	if err := r.Run(":8086"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
