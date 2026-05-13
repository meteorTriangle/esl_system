package handler

import (
	"net/http"

	"esl_backend/internal/models/dto"
	"esl_backend/internal/service"

	"github.com/gin-gonic/gin"
)

type FontHandler struct{ svc *service.FontService }

func NewFontHandler(svc *service.FontService) *FontHandler { return &FontHandler{svc: svc} }

func (h *FontHandler) List(c *gin.Context) {
	infos, err := h.svc.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"total": len(infos), "items": infos})
}

func (h *FontHandler) Upload(c *gin.Context) {
	// Accept both 'font' (frontend) and 'file' for compatibility
	file, header, err := c.Request.FormFile("font")
	if err != nil {
		file, header, err = c.Request.FormFile("file")
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: 400, Message: "missing file field (use 'font' or 'file')"})
		return
	}
	defer file.Close()

	buf := make([]byte, header.Size)
	if _, err := file.Read(buf); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	if err := h.svc.Upload(header.Filename, buf); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, dto.SuccessResponse{Code: 201, Message: "uploaded", Data: header.Filename})
}

func (h *FontHandler) Download(c *gin.Context) {
	data, err := h.svc.Download(c.Param("filename"))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: 404, Message: "Font not found"})
		return
	}
	c.Data(http.StatusOK, "application/octet-stream", data)
}

func (h *FontHandler) Preview(c *gin.Context) {
	path, err := h.svc.GetPath(c.Param("filename"))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: 404, Message: "Font not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"filename": c.Param("filename"), "path": path})
}

func (h *FontHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(c.Param("filename")); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
