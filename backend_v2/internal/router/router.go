package router

import (
	"esl_backend/internal/handler"
	"esl_backend/internal/handler/middleware"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Health   *handler.HealthHandler
	Gateway  *handler.GatewayHandler
	WS       *handler.WSHandler
	Tag      *handler.TagHandler
	Product  *handler.ProductHandler
	Layout   *handler.LayoutHandler
	Font     *handler.FontHandler
	ESLModel *handler.ESLModelHandler
	Discount *handler.DiscountHandler
}

func SetupRouter(h *Handlers) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.ErrorHandler())

	v2 := r.Group("/api/v2")
	{
		v2.GET("/health", h.Health.Check)

		// Gateway
		gw := v2.Group("/gateways")
		{
			gw.GET("", h.Gateway.List)
			gw.GET("/events", h.Gateway.SSE)
			gw.GET("/:id", h.Gateway.Get)
			gw.POST("", h.Gateway.Create)
			gw.PUT("/:id", h.Gateway.Update)
			gw.DELETE("/:id", h.Gateway.Delete)
		}

		// WebSocket
		v2.GET("/ws/gateways/:id", h.WS.Handle)

		// Tags
		tags := v2.Group("/tags")
		{
			tags.GET("", h.Tag.List)
			tags.GET("/:mac", h.Tag.Get)
			tags.POST("", h.Tag.Create)
			tags.PUT("/:mac", h.Tag.Update)
			tags.DELETE("/:mac", h.Tag.Delete)
			tags.POST("/:mac/refresh", h.Tag.Refresh)
		}

		// Products
		products := v2.Group("/products")
		{
			products.GET("", h.Product.List)
			products.GET("/:id", h.Product.Get)
			products.POST("", h.Product.Create)
			products.PUT("/:id", h.Product.Update)
			products.DELETE("/:id", h.Product.Delete)
		}

		// Layouts
		layouts := v2.Group("/layouts")
		{
			layouts.GET("", h.Layout.List)
			layouts.GET("/:id", h.Layout.Get)
			layouts.POST("", h.Layout.Create)
			layouts.PUT("/:id", h.Layout.Update)
			layouts.DELETE("/:id", h.Layout.Delete)
			layouts.POST("/:id/preview", h.Layout.Preview)
		}

		// Fonts
		fonts := v2.Group("/fonts")
		{
			fonts.GET("", h.Font.List)
			fonts.POST("/upload", h.Font.Upload)
			fonts.GET("/:filename", h.Font.Download)
			fonts.GET("/:filename/preview", h.Font.Preview)
			fonts.DELETE("/:filename", h.Font.Delete)
		}

		// ESL Models
		eslModels := v2.Group("/esl-models")
		{
			eslModels.GET("", h.ESLModel.List)
			eslModels.GET("/:id", h.ESLModel.Get)
			eslModels.POST("", h.ESLModel.Create)
			eslModels.PUT("/:id", h.ESLModel.Update)
			eslModels.DELETE("/:id", h.ESLModel.Delete)
		}

		// Discounts
		discounts := v2.Group("/discounts")
		{
			discounts.GET("", h.Discount.List)
			discounts.GET("/:id", h.Discount.Get)
			discounts.POST("", h.Discount.Create)
			discounts.PUT("/:id", h.Discount.Update)
			discounts.DELETE("/:id", h.Discount.Delete)
		}
	}

	return r
}
