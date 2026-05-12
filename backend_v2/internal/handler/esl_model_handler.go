package handler

import (
	"net/http"

	"esl_backend/internal/models"
	"esl_backend/internal/models/dto"
	"esl_backend/internal/service"

	"github.com/gin-gonic/gin"
)

type ESLModelHandler struct{ svc *service.ESLModelService }

func NewESLModelHandler(svc *service.ESLModelService) *ESLModelHandler {
	return &ESLModelHandler{svc: svc}
}

func (h *ESLModelHandler) List(c *gin.Context) {
	list, err := h.svc.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"total": len(list), "items": list})
}

func (h *ESLModelHandler) Get(c *gin.Context) {
	m, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: 404, Message: "ESL Model not found"})
		return
	}
	c.JSON(http.StatusOK, m)
}

func (h *ESLModelHandler) Create(c *gin.Context) {
	var req dto.CreateESLModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: 400, Message: err.Error()})
		return
	}
	m := &models.ESLModel{
		ID:        req.ID,
		Name:      req.Name,
		Width:     req.Width,
		Height:    req.Height,
		ColorMode: req.ColorMode,
		PanelSize: req.PanelSize,
	}
	if err := h.svc.Create(m); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, m)
}

func (h *ESLModelHandler) Update(c *gin.Context) {
	var req dto.UpdateESLModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: 400, Message: err.Error()})
		return
	}
	existing, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: 404, Message: "ESL Model not found"})
		return
	}
	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Width != nil {
		existing.Width = *req.Width
	}
	if req.Height != nil {
		existing.Height = *req.Height
	}
	if req.ColorMode != nil {
		existing.ColorMode = *req.ColorMode
	}
	if req.PanelSize != nil {
		existing.PanelSize = *req.PanelSize
	}
	if err := h.svc.Update(c.Param("id"), existing); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, existing)
}

func (h *ESLModelHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
