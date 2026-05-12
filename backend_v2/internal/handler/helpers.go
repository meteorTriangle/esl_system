package handler

import (
	"strconv"

	"esl_backend/internal/repository"

	"github.com/gin-gonic/gin"
)

// parsePageQuery 從 Query String 解析分頁參數
func parsePageQuery(c *gin.Context) repository.PageQuery {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	return repository.PageQuery{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("search"),
	}
}
