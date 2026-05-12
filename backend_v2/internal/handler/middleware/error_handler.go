package middleware

import (
	"net/http"

	"esl_backend/internal/models/dto"

	"github.com/gin-gonic/gin"
)

// ErrorHandler 統一攔截 c.Error() 累積的錯誤，以標準格式回傳
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last()

		switch c.Writer.Status() {
		case http.StatusBadRequest:
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    http.StatusBadRequest,
				Message: err.Error(),
			})
		case http.StatusNotFound:
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Code:    http.StatusNotFound,
				Message: err.Error(),
			})
		default:
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
				Code:    http.StatusInternalServerError,
				Message: "內部伺服器錯誤",
			})
		}
	}
}

// AbortWithError 輔助函式：設定狀態碼、附加錯誤、中止請求
func AbortWithError(c *gin.Context, status int, err error) {
	c.Status(status)
	_ = c.Error(err)
	c.Abort()
}
