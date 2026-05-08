package service

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io/ioutil"
	"log"
	"path/filepath"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"

	"esl-backend/internal/models"
)

var (
	chineseFont *truetype.Font
)

func init() {
	// 加載中文字體
	fontPath := filepath.Join("fonts", "NotoSansSC-Regular.ttf")
	fontBytes, err := ioutil.ReadFile(fontPath)
	if err != nil {
		log.Printf("警告：無法載入中文字體 %s: %v，將使用基礎字體", fontPath, err)
		return
	}

	chineseFont, err = freetype.ParseFont(fontBytes)
	if err != nil {
		log.Printf("警告：無法解析中文字體: %v", err)
	} else {
		log.Printf("中文字體載入成功: %s", fontPath)
	}
}

// generateProductImage 根據標籤和商品資訊自動合成圖片
// 策略：先以橫式（landscape）生成，最後旋轉90度轉為直式（portrait）送入電子紙
func generateProductImage(width, height int, colorMode byte, product *models.Product) string {
	// 交換寬高：先以橫式生成（實際繪製時用 height x width）
	landscapeWidth := height  // 橫式的寬 = 直式的高
	landscapeHeight := width  // 橫式的高 = 直式的寬

	img := image.NewRGBA(image.Rect(0, 0, landscapeWidth, landscapeHeight))

	white := color.RGBA{255, 255, 255, 255}

	// 初始化白底
	draw.Draw(img, img.Bounds(), &image.Uniform{white}, image.Point{}, draw.Src)

	if product != nil {
		renderProductLabel(img, landscapeWidth, landscapeHeight, colorMode, product)
	} else {
		renderEmptyLabel(img, landscapeWidth, landscapeHeight)
	}

	// 旋轉90度（順時針），轉為直式
	rotatedImg := rotateImage90(img)

	return encodeToESLFormatBase64(rotatedImg, width, height, colorMode)
}

// renderProductLabel 繪製商品標籤（橫式佈局）
func renderProductLabel(img *image.RGBA, w, h int, colorMode byte, product *models.Product) {
	black := color.RGBA{0, 0, 0, 255}
	red := color.RGBA{255, 0, 0, 255}

	// 根據螢幕大小決定字體尺寸（縮小以確保都能顯示）
	titleSize := scaleFontSize(h, 0.18)   // 標題約佔高度 18%（之前25%太大）
	priceSize := scaleFontSize(h, 0.28)   // 價格約佔高度 28%（之前35%太大）
	normalSize := scaleFontSize(h, 0.10)  // 一般文字約 10%
	smallSize := scaleFontSize(h, 0.07)   // 小字約 7%

	log.Printf("[ImageGen] Canvas: %dx%d, Title:%.1f Price:%.1f Normal:%.1f Small:%.1f", 
		w, h, titleSize, priceSize, normalSize, smallSize)

	yOffset := int(titleSize * 0.3) // 從頂部留一點邊距開始

	// 商品名稱（支援中文）
	log.Printf("[ImageGen] 繪製商品名稱: %s at y=%d", product.Name, yOffset)
	drawText(img, 10, yOffset, product.Name, titleSize, black)
	yOffset += int(titleSize * 1.2)

	// 價格（紅色顯示，如果支援三色）
	priceColor := black
	if colorMode == 2 {
		priceColor = red
	}

	priceText := fmt.Sprintf("¥%.2f", product.Price)
	log.Printf("[ImageGen] 繪製價格: %s at y=%d", priceText, yOffset)
	drawText(img, 10, yOffset, priceText, priceSize, priceColor)
	yOffset += int(priceSize * 1.2)

	// 原價（劃線價，黑色而不是灰色以確保顯示）
	if product.OriginalPrice != nil && *product.OriginalPrice > product.Price {
		origText := fmt.Sprintf("原價: ¥%.2f", *product.OriginalPrice)
		log.Printf("[ImageGen] 繪製原價: %s at y=%d", origText, yOffset)
		drawText(img, 10, yOffset, origText, normalSize, black) // 改用黑色
		yOffset += int(normalSize * 1.1)
	}

	// 庫存狀態
	stockText := "庫存: "
	switch product.StockStatus {
	case "sufficient":
		stockText += "充足"
	case "low":
		stockText += "偏低"
	case "out_of_stock":
		stockText += "缺貨"
	default:
		stockText += "未知"
	}
	log.Printf("[ImageGen] 繪製庫存: %s at y=%d", stockText, yOffset)
	drawText(img, 10, yOffset, stockText, smallSize, black)
	yOffset += int(smallSize * 1.3)

	// 條碼（如果有 Barcode 資料）- 確保條碼不會太大
	if product.Barcode != "" {
		barcodeHeight := int(float64(h) * 0.15) // 縮小到 15%
		barcodeImg, err := generateBarcode(product.Barcode, w-20, barcodeHeight)
		if err == nil {
			// 放置在底部
			barcodeY := h - barcodeImg.Bounds().Dy() - 5
			log.Printf("[ImageGen] 繪製條碼: %s 於位置 y=%d (height=%d)", product.Barcode, barcodeY, barcodeImg.Bounds().Dy())
			drawImageAt(img, barcodeImg, 10, barcodeY)
		} else {
			// 條碼生成失敗，顯示文字
			log.Printf("[ImageGen] 條碼生成失敗: %v，改為顯示文字", err)
			drawText(img, 10, yOffset, "SKU: "+product.Barcode, smallSize, black)
		}
	}

	log.Printf("[ImageGen] 最終 yOffset: %d (canvas height: %d)", yOffset, h)
}

// renderEmptyLabel 繪製空白標籤
func renderEmptyLabel(img *image.RGBA, w, h int) {
	black := color.RGBA{0, 0, 0, 255}
	normalSize := scaleFontSize(h, 0.15)

	drawText(img, 20, h/2-10, "未綁定商品", normalSize, black)
	drawText(img, 20, h/2+int(normalSize*1.5), "請在後台設定", normalSize*0.8, black)
}

// scaleFontSize 根據畫布高度計算合適的字體大小
func scaleFontSize(canvasHeight int, ratio float64) float64 {
	return float64(canvasHeight) * ratio
}

// drawText 使用 FreeType 繪製文字（支援中文），並加粗以改善電子紙顯示效果
func drawText(img *image.RGBA, x, y int, text string, size float64, col color.Color) {
	if chineseFont == nil {
		// 降級使用基礎字體（不支援中文）
		log.Printf("警告：中文字體未載入，跳過文字 '%s'", text)
		return
	}

	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(chineseFont)
	c.SetFontSize(size)
	c.SetClip(img.Bounds())
	c.SetDst(img)
	c.SetSrc(image.NewUniform(col))
	c.SetHinting(font.HintingNone) // 禁用 hinting 避免 stack overflow

	// 多次繪製以加粗字體（提升電子紙顯示效果）
	offsets := []struct{ dx, dy int }{
		{0, 0},   // 原始位置
		{1, 0},   // 右偏移
		{0, 1},   // 下偏移
		{1, 1},   // 右下偏移
	}
	
	for _, offset := range offsets {
		ptBold := freetype.Pt(x+offset.dx, y+offset.dy+int(c.PointToFixed(size)>>6))
		_, err := c.DrawString(text, ptBold)
		if err != nil {
			log.Printf("繪製文字失敗 (text='%s', size=%.1f, offset=%v): %v", text, size, offset, err)
			break
		}
	}
}

// generateBarcode 生成 Code128 條碼圖片
func generateBarcode(code string, width, height int) (image.Image, error) {
	barcodeObj, err := code128.Encode(code)
	if err != nil {
		return nil, err
	}

	// 縮放到指定尺寸
	scaled, err := barcode.Scale(barcodeObj, width, height)
	if err != nil {
		return nil, err
	}

	return scaled, nil
}

// drawImageAt 將圖片繪製到指定位置
func drawImageAt(dst *image.RGBA, src image.Image, x, y int) {
	r := src.Bounds()
	r = r.Add(image.Pt(x, y))
	draw.Draw(dst, r, src, image.Point{}, draw.Over)
}

// rotateImage90 順時針旋轉 90 度（橫式→直式）
func rotateImage90(src *image.RGBA) *image.RGBA {
	srcBounds := src.Bounds()
	w := srcBounds.Dx()
	h := srcBounds.Dy()

	// 新圖尺寸：寬高互換
	dst := image.NewRGBA(image.Rect(0, 0, h, w))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// 順時針 90 度：(x, y) → (h-1-y, x)
			dst.Set(h-1-y, x, src.At(x, y))
		}
	}

	return dst
}

// encodeToESLFormatBase64 編碼為電子紙格式（1-bit BW 或 2-bit BWR）
func encodeToESLFormatBase64(img *image.RGBA, width, height int, colorMode byte) string {
	buf := new(bytes.Buffer)

	// 黑白 Plane 編碼：1 = 白色，0 = 黑色
	for y := 0; y < height; y++ {
		var currentByte byte = 0
		var bitIdx uint = 0

		for x := 0; x < width; x++ {
			c := img.At(x, y)
			r, g, b, _ := c.RGBA()

			// 判斷是否為白色（亮度高於閥值）
			brightness := (r + g + b) / 3
			bitValue := byte(1) // 白色 = 1
			if brightness < 32768 {
				bitValue = 0 // 黑色 = 0
			}

			if bitValue == 1 {
				currentByte |= (1 << (7 - bitIdx))
			}

			bitIdx++
			if bitIdx == 8 {
				buf.WriteByte(currentByte)
				currentByte = 0
				bitIdx = 0
			}
		}
		if bitIdx > 0 {
			buf.WriteByte(currentByte)
		}
	}

	// 紅色 Plane 編碼（僅三色模式）
	if colorMode == 2 {
		for y := 0; y < height; y++ {
			var currentByte byte = 0
			var bitIdx uint = 0

			for x := 0; x < width; x++ {
				c := img.At(x, y)
				r, g, b, _ := c.RGBA()

				// 判斷是否為紅色（高 R，低 GB）
				bitValue := byte(0)
				if r > 40000 && g < 20000 && b < 20000 {
					bitValue = 1
				}

				if bitValue == 1 {
					currentByte |= (1 << (7 - bitIdx))
				}

				bitIdx++
				if bitIdx == 8 {
					buf.WriteByte(currentByte)
					currentByte = 0
					bitIdx = 0
				}
			}
			if bitIdx > 0 {
				buf.WriteByte(currentByte)
			}
		}
	}

	return base64.StdEncoding.EncodeToString(buf.Bytes())
}
