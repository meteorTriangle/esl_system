package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

const fontsDir = "./fonts"

// UploadFont handles font file upload
func UploadFont(c *gin.Context) {
	file, err := c.FormFile("font")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	// 驗證檔案副檔名
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".ttf" && ext != ".otf" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only .ttf and .otf font files are allowed"})
		return
	}

	// 確保 fonts 目錄存在
	if err := os.MkdirAll(fontsDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create fonts directory"})
		return
	}

	// 儲存檔案
	filePath := filepath.Join(fontsDir, file.Filename)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save font file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Font uploaded successfully",
		"filename": file.Filename,
	})
}

// ListFonts returns available font files
func ListFonts(c *gin.Context) {
	files, err := os.ReadDir(fontsDir)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusOK, []string{})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read fonts directory"})
		return
	}

	var fonts []string
	for _, file := range files {
		if !file.IsDir() {
			ext := strings.ToLower(filepath.Ext(file.Name()))
			if ext == ".ttf" || ext == ".otf" {
				fonts = append(fonts, file.Name())
			}
		}
	}

	c.JSON(http.StatusOK, fonts)
}

// DeleteFont removes a font file
func DeleteFont(c *gin.Context) {
	filename := c.Param("filename")

	// 防止路徑遍歷攻擊
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid filename"})
		return
	}

	// 不允許刪除預設字體
	if filename == "NotoSansSC-Regular.ttf" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Cannot delete default font"})
		return
	}

	filePath := filepath.Join(fontsDir, filename)
	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Font file not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete font file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Font %s deleted successfully", filename)})
}

// DownloadFont allows downloading a font file
func DownloadFont(c *gin.Context) {
	filename := c.Param("filename")

	// 防止路徑遍歷攻擊
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid filename"})
		return
	}

	filePath := filepath.Join(fontsDir, filename)
	
	// 檢查檔案是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Font file not found"})
		return
	}

	c.FileAttachment(filePath, filename)
}

// PreviewFont returns font metadata or sample text
func PreviewFont(c *gin.Context) {
	filename := c.Param("filename")

	if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid filename"})
		return
	}

	filePath := filepath.Join(fontsDir, filename)
	
	// 檢查檔案是否存在並獲取大小
	fileInfo, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Font file not found"})
		return
	}

	// 開啟檔案讀取前幾個位元組以判斷字體類型
	file, err := os.Open(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open font file"})
		return
	}
	defer file.Close()

	header := make([]byte, 4)
	_, err = io.ReadFull(file, header)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read font header"})
		return
	}

	fontType := "Unknown"
	if string(header[:4]) == "OTTO" {
		fontType = "OpenType (CFF)"
	} else if header[0] == 0x00 && header[1] == 0x01 && header[2] == 0x00 && header[3] == 0x00 {
		fontType = "TrueType"
	} else if string(header[:4]) == "true" || string(header[:4]) == "typ1" {
		fontType = "TrueType"
	}

	c.JSON(http.StatusOK, gin.H{
		"filename": filename,
		"size":     fileInfo.Size(),
		"type":     fontType,
		"modified": fileInfo.ModTime(),
	})
}
