package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 記錄每個 HTTP 請求的方法、路徑、狀態碼與耗時
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		duration := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()

		if query != "" {
			path = path + "?" + query
		}

		fmt.Printf("[GIN] %s | %3d | %12v | %s | %-7s %s\n",
			time.Now().Format("2006/01/02 - 15:04:05"),
			status,
			duration,
			clientIP,
			c.Request.Method,
			path,
		)
	}
}
