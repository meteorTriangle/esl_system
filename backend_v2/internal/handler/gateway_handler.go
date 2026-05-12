package handler

import (
	"net/http"
	"time"

	"esl_backend/internal/models/dto"
	"esl_backend/internal/service"

	"github.com/gin-gonic/gin"
)

type GatewayHandler struct {
	svc       *service.GatewayService
	wsManager *service.WSManager
}

func NewGatewayHandler(svc *service.GatewayService, wsManager *service.WSManager) *GatewayHandler {
	return &GatewayHandler{svc: svc, wsManager: wsManager}
}

func (h *GatewayHandler) List(c *gin.Context) {
	list, err := h.svc.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"total": len(list), "items": list})
}

func (h *GatewayHandler) Get(c *gin.Context) {
	gw, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: 404, Message: "Gateway not found"})
		return
	}
	c.JSON(http.StatusOK, gw)
}

func (h *GatewayHandler) Create(c *gin.Context) {
	var req dto.CreateGatewayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: 400, Message: err.Error()})
		return
	}
	gw, err := h.svc.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gw)
}

func (h *GatewayHandler) Update(c *gin.Context) {
	var req dto.UpdateGatewayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: 400, Message: err.Error()})
		return
	}
	gw, err := h.svc.Update(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gw)
}

func (h *GatewayHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// SSE 推播 Gateway 狀態事件給前端
func (h *GatewayHandler) SSE(c *gin.Context) {
	ch := h.wsManager.Subscribe()
	defer h.wsManager.Unsubscribe(ch)

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Writer.Flush()

	for {
		select {
		case ev := <-ch:
			c.SSEvent("gateway-status", gin.H{
				"gateway_id": ev.GatewayID,
				"status":     ev.Status,
				"timestamp":  ev.Timestamp.Format(time.RFC3339),
			})
			c.Writer.Flush()
		case <-c.Request.Context().Done():
			return
		}
	}
}
