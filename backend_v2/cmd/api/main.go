package main

import (
	"log"

	"esl_backend/internal/config"
	"esl_backend/internal/handler"
	"esl_backend/internal/repository/file"
	mysqlrepo "esl_backend/internal/repository/mysql"
	"esl_backend/internal/router"
	"esl_backend/internal/service"
)

func main() {
	// 1. Load config
	cfg := config.LoadConfig()

	// 2. Connect DB
	db := config.ConnectDB(cfg)

	// 3. Init Repositories
	gatewayRepo  := mysqlrepo.NewGatewayRepo(db)
	tagRepo      := mysqlrepo.NewTagRepo(db)
	productRepo  := mysqlrepo.NewProductRepo(db)
	discountRepo := mysqlrepo.NewDiscountRepo(db)
	layoutRepo   := file.NewLayoutFileRepo(cfg.LayoutsDir)
	fontRepo     := file.NewFontFileRepo(cfg.FontsDir)
	eslModelRepo := file.NewESLModelFileRepo(cfg.ESLModelsDir)

	// 4. Init Services
	gatewayService  := service.NewGatewayService(gatewayRepo)
	wsManager       := service.NewWSManager(gatewayRepo)
	eslModelService := service.NewESLModelService(eslModelRepo)
	fontService     := service.NewFontService(fontRepo)
	layoutService   := service.NewLayoutService(layoutRepo)
	tagService      := service.NewTagService(tagRepo, wsManager)
	productService  := service.NewProductService(productRepo, tagRepo, wsManager)
	discountService := service.NewDiscountService(discountRepo)

	// 5. Init Handlers
	handlers := &router.Handlers{
		Health:   handler.NewHealthHandler(),
		Gateway:  handler.NewGatewayHandler(gatewayService, wsManager),
		WS:       handler.NewWSHandler(wsManager),
		Tag:      handler.NewTagHandler(tagService),
		Product:  handler.NewProductHandler(productService),
		Layout:   handler.NewLayoutHandler(layoutService),
		Font:     handler.NewFontHandler(fontService),
		ESLModel: handler.NewESLModelHandler(eslModelService),
		Discount: handler.NewDiscountHandler(discountService),
	}

	// 6. Setup Router
	r := router.SetupRouter(handlers)

	// 7. Start Server
	addr := ":" + cfg.APIPort
	log.Printf("🚀 Backend V2 starting on %s", addr)
	log.Printf("📁 Data directory: %s", cfg.DataDir)
	if err := r.Run(addr); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
