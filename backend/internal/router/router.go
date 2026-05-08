package router

import (
	"esl-backend/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 允許 CORS 設定 (如果前端會有跨域問題)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// API 群組
	api := r.Group("/api/v1")
	{
		api.GET("/health", handler.HealthCheck)

		// Gateways 管理 API
		gateways := api.Group("/gateways")
		{
			gateways.GET("", handler.GetGateways)          // GET /api/v1/gateways
			gateways.GET("/events", handler.GatewayStatusSSE) // GET /api/v1/gateways/events (SSE)
			gateways.GET("/:id", handler.GetGateway)       // GET /api/v1/gateways/:id
			gateways.POST("", handler.CreateGateway)       // POST /api/v1/gateways
			gateways.PUT("/:id", handler.UpdateGateway)    // PUT /api/v1/gateways/:id
			gateways.DELETE("/:id", handler.DeleteGateway) // DELETE /api/v1/gateways/:id
		}

		// WebSockets 路由 (Gateway 直接透過此端點與後端建立持久連線)
		api.GET("/ws/gateways/:id", handler.GatewayWSHandler)

		// Tags 管理 API
		tags := api.Group("/tags")
		{
			tags.GET("", handler.GetTags)                  // GET /api/v1/tags
			tags.GET("/:mac", handler.GetTag)              // GET /api/v1/tags/:mac
			tags.POST("", handler.CreateTag)               // POST /api/v1/tags
			tags.PUT("/:mac", handler.UpdateTag)           // PUT /api/v1/tags/:mac
			tags.DELETE("/:mac", handler.DeleteTag)        // DELETE /api/v1/tags/:mac
			tags.POST("/:mac/refresh", handler.RefreshTag) // POST /api/v1/tags/:mac/refresh (觸發更新畫面)
		}

		// Products 管理 API
		products := api.Group("/products")
		{
			products.GET("", handler.GetProducts)
			products.GET("/:id", handler.GetProduct)
			products.POST("", handler.CreateProduct)
			products.PUT("/:id", handler.UpdateProduct)
			products.DELETE("/:id", handler.DeleteProduct)
		}

		// Templates 管理 API
		templates := api.Group("/templates")
		{
			templates.GET("", handler.GetTemplates)
			templates.GET("/:id", handler.GetTemplate)
			templates.POST("", handler.CreateTemplate)
			templates.PUT("/:id", handler.UpdateTemplate)
			templates.DELETE("/:id", handler.DeleteTemplate)
		}

		// Fonts 管理 API
		fonts := api.Group("/fonts")
		{
			fonts.GET("", handler.ListFonts)                    // GET /api/v1/fonts
			fonts.POST("/upload", handler.UploadFont)           // POST /api/v1/fonts/upload
			fonts.GET("/:filename", handler.DownloadFont)       // GET /api/v1/fonts/:filename
			fonts.GET("/:filename/preview", handler.PreviewFont) // GET /api/v1/fonts/:filename/preview
			fonts.DELETE("/:filename", handler.DeleteFont)      // DELETE /api/v1/fonts/:filename
		}
	}

	return r
}
