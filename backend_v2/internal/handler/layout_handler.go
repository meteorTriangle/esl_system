package handler

import (
	"encoding/base64"
	"net/http"

	"esl_backend/internal/models"
	"esl_backend/internal/models/dto"
	"esl_backend/internal/service"

	"github.com/gin-gonic/gin"
)

type LayoutHandler struct{ svc *service.LayoutService }

func NewLayoutHandler(svc *service.LayoutService) *LayoutHandler { return &LayoutHandler{svc: svc} }

func (h *LayoutHandler) List(c *gin.Context) {
	list, err := h.svc.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"total": len(list), "items": list})
}

func (h *LayoutHandler) Get(c *gin.Context) {
	l, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: 404, Message: "Layout not found"})
		return
	}
	c.JSON(http.StatusOK, l)
}

func (h *LayoutHandler) Create(c *gin.Context) {
	var l models.Layout
	if err := c.ShouldBindJSON(&l); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: 400, Message: err.Error()})
		return
	}
	if err := h.svc.Create(&l); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, l)
}

func (h *LayoutHandler) Update(c *gin.Context) {
	var l models.Layout
	if err := c.ShouldBindJSON(&l); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: 400, Message: err.Error()})
		return
	}
	if err := h.svc.Update(c.Param("id"), &l); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, l)
}

func (h *LayoutHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// Preview renders a layout and returns a PNG image encoded as base64.
// Body (optional): { "color_mode": "BW", "data": {"product_name": "...", ...} }
func (h *LayoutHandler) Preview(c *gin.Context) {
	var req dto.LayoutPreviewRequest
	_ = c.ShouldBindJSON(&req)

	colorMode := ""
	if req.ColorMode != nil {
		colorMode = *req.ColorMode
	}

	pngData, w, h2, cm, err := h.svc.PreviewPNG(c.Param("id"), req.Data, colorMode, req.LayoutConfig)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"color_mode": cm,
		"width":      w,
		"height":     h2,
		"mime":       "image/png",
		"data":       base64.StdEncoding.EncodeToString(pngData),
	})
}
