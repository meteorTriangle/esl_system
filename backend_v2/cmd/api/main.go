package main

import (
	"context"
	"log"
	"strings"

	"esl_backend/internal/config"
	"esl_backend/internal/handler"
	"esl_backend/internal/models"
	"esl_backend/internal/repository/file"
	mysqlrepo "esl_backend/internal/repository/mysql"
	"esl_backend/internal/router"
	"esl_backend/internal/service"

	"gorm.io/gorm"
)

func main() {
	// 1. Load config
	cfg := config.LoadConfig()

	// 2. Connect DB
	db := config.ConnectDB(cfg)

	// 3. Schema migration
	runMigrations(db)

	// 4. Init Repositories
	gatewayRepo  := mysqlrepo.NewGatewayRepo(db)
	tagRepo      := mysqlrepo.NewTagRepo(db)
	productRepo  := mysqlrepo.NewProductRepo(db)
	discountRepo := mysqlrepo.NewDiscountRepo(db)
	layoutRepo   := file.NewLayoutFileRepo(cfg.LayoutsDir)
	fontRepo     := file.NewFontFileRepo(cfg.FontsDir)
	eslModelRepo := file.NewESLModelFileRepo(cfg.ESLModelsDir)

	// 5. Init Services
	gatewayService  := service.NewGatewayService(gatewayRepo)
	wsManager       := service.NewWSManager(gatewayRepo)
	eslModelService := service.NewESLModelService(eslModelRepo)
	fontService     := service.NewFontService(fontRepo)
	layoutService   := service.NewLayoutService(layoutRepo, eslModelRepo, fontRepo, cfg.LayoutsDir)
	tagService      := service.NewTagService(tagRepo, wsManager)
	productService  := service.NewProductService(productRepo, tagRepo, wsManager)
	discountService := service.NewDiscountService(discountRepo)

	// 5.5 Start background Tag Dispatcher
	dispatcher := service.NewTagDispatcher(tagRepo, productRepo, layoutService, wsManager)
	go dispatcher.Start(context.Background())

	// 6. Init Handlers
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

	// 7. Setup Router
	r := router.SetupRouter(handlers)

	// 8. Start Server
	addr := ":" + cfg.APIPort
	log.Printf("🚀 Backend V2 starting on %s", addr)
	log.Printf("📁 Data directory: %s", cfg.DataDir)
	if err := r.Run(addr); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}

// runMigrations ensures DB schema matches V2 models.
// Handles the V1→V2 transition where products.id was VARCHAR.
func runMigrations(db *gorm.DB) {
	// Check if products.id is still VARCHAR (V1 schema)
	type colInfo struct {
		Field string
		Type  string
	}
	var col colInfo
	if err := db.Raw("SHOW COLUMNS FROM products WHERE Field = 'id'").Scan(&col).Error; err == nil {
		if !strings.Contains(col.Type, "int") {
			log.Println("[Migration] products.id is VARCHAR (V1 schema) — dropping and recreating table")
			db.Exec("DROP TABLE IF EXISTS products")
		}
	}
	if err := db.AutoMigrate(
		&models.Product{},
		&models.Gateway{},
		&models.Tag{},
	); err != nil {
		log.Printf("[Migration] AutoMigrate warning: %v", err)
	}
	log.Println("[Migration] Schema up to date")
}
