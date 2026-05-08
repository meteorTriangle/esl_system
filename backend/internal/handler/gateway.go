package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"esl-backend/internal/service"

	"github.com/gin-gonic/gin"
)

// GatewayStatusSSE 以 Server-Sent Events 即時推播 gateway 連線狀態
func GatewayStatusSSE(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no") // 讓 nginx 不要 buffer

	ch := service.SubscribeStatusEvents()
	defer service.UnsubscribeStatusEvents(ch)

	clientGone := c.Request.Context().Done()
	for {
		select {
		case <-clientGone:
			return
		case evt, ok := <-ch:
			if !ok {
				return
			}
			data, _ := json.Marshal(evt)
			fmt.Fprintf(c.Writer, "data: %s\n\n", data)
			c.Writer.Flush()
		}
	}
}

// GetGateways 列出所有網關
func GetGateways(c *gin.Context) {
	gateways, err := service.GetAllGateways()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve gateways"})
		return
	}
	c.JSON(http.StatusOK, gateways)
}

// GetGateway 取得單一網關
func GetGateway(c *gin.Context) {
	id := c.Param("id")
	gateway, err := service.GetGatewayByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Gateway not found"})
		return
	}
	c.JSON(http.StatusOK, gateway)
}

// CreateGateway 新增網關
func CreateGateway(c *gin.Context) {
	var req service.CreateGatewayReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	gateway, err := service.CreateGateway(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create gateway", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gateway)
}

// UpdateGateway 更新網關資訊
func UpdateGateway(c *gin.Context) {
	id := c.Param("id")
	var req service.UpdateGatewayReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	gateway, err := service.UpdateGateway(id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update gateway", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gateway)
}

// DeleteGateway 刪除網關
func DeleteGateway(c *gin.Context) {
	id := c.Param("id")
	err := service.DeleteGateway(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete gateway"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Gateway deleted successfully"})
}
