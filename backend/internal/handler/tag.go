package handler

import (
	"net/http"

	"esl-backend/internal/service"
	"github.com/gin-gonic/gin"
)

func GetTags(c *gin.Context) {
	tags, err := service.GetAllTags()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tags"})
		return
	}
	c.JSON(http.StatusOK, tags)
}

func GetTag(c *gin.Context) {
	mac := c.Param("mac")
	tag, err := service.GetTagByMAC(mac)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tag not found"})
		return
	}
	c.JSON(http.StatusOK, tag)
}

func CreateTag(c *gin.Context) {
	var req service.CreateTagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tag, err := service.CreateTag(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create tag", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, tag)
}

func UpdateTag(c *gin.Context) {
	mac := c.Param("mac")
	var req service.UpdateTagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tag, err := service.UpdateTag(mac, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update tag", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tag)
}

func DeleteTag(c *gin.Context) {
	mac := c.Param("mac")
	err := service.DeleteTag(mac)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete tag"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Tag deleted successfully"})
}

// RefreshTag API 用於手動推送更新畫面到標籤
func RefreshTag(c *gin.Context) {
	mac := c.Param("mac")
	err := service.RefreshTag(mac)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to trigger tag refresh", "details": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Refresh command sent successfully"})
}
