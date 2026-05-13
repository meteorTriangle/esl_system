package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	qrcode "github.com/skip2/go-qrcode"

	"esl_backend/internal/models"
)

// DrawQRCode renders a QR-code onto dst.
// Scaling is always integer-multiples only (nearest-neighbour); no antialiasing.
func DrawQRCode(dst *image.NRGBA, elem models.LayoutQRCodeElement) error {
	value := elem.PreviewValue
	if value == "" {
		return nil
	}

	// 1. Generate QR at smallest size (size=1 means 1px per module)
	q, err := qrcode.New(value, qrcode.Medium)
	if err != nil {
		return fmt.Errorf("draw_qrcode: encode %q: %w", value, err)
	}
	q.DisableBorder = true
	// Generate at native module resolution (1px per module)
	nativeImg := q.Image(0) // size=0 → uses the internal minimal size

	nativeSize := nativeImg.Bounds().Dx()

	// 2. Determine integer scale factor
	scale := elem.Scale
	if scale <= 0 {
		scale = MaxIntegerScale(nativeSize, nativeSize, elem.Width, elem.Height)
		if scale < 1 {
			scale = 1
		}
	}

	// 3. Scale with nearest-neighbour (no antialiasing)
	scaledImg := NearestNeighborScale(nativeImg, scale)

	// 4. Colorise
	barCol := MustParseHexColor(elem.Color)
	if IsTransparent(barCol) {
		barCol = color.RGBA{0, 0, 0, 255}
	}
	bgCol := MustParseHexColor(elem.BgColor)

	col := coloriseMonochrome(scaledImg, barCol, bgCol)

	// 5. Blit
	dstRect := image.Rect(elem.X, elem.Y, elem.X+col.Bounds().Dx(), elem.Y+col.Bounds().Dy())
	draw.Draw(dst, dstRect, col, image.Point{}, draw.Over)
	return nil
}
