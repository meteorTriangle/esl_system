package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"

	"esl_backend/internal/models"
)

// DrawBarcode renders a Code128 barcode onto dst.
// Scaling is always integer-multiples only (nearest-neighbour); no antialiasing.
func DrawBarcode(dst *image.NRGBA, elem models.LayoutBarcodeElement) error {
	value := elem.PreviewValue
	if value == "" {
		return nil
	}

	// 1. Encode barcode at 1:1 (natural module width)
	bc, err := code128.Encode(value)
	if err != nil {
		return fmt.Errorf("draw_barcode: encode %q: %w", value, err)
	}

	// 2. Determine integer scale factor based on width only.
	//    Height is always stretched to elem.Height so bars fill the element.
	nativeW := bc.Bounds().Dx()
	scale := elem.Scale
	if scale <= 0 {
		scale = elem.Width / nativeW
		if scale < 1 {
			scale = 1
		}
	}
	scaledW := nativeW * scale
	scaledH := elem.Height
	if scaledH < 1 {
		scaledH = 1
	}

	// 3. Scale barcode to final pixel dimensions via boombuler/barcode.Scale
	//    (nearest-neighbour internally), then convert to *image.NRGBA.
	scaledBc, err := barcode.Scale(bc, scaledW, scaledH)
	if err != nil {
		return fmt.Errorf("draw_barcode: scale: %w", err)
	}
	scaledImg := image.NewNRGBA(scaledBc.Bounds())
	for y := scaledBc.Bounds().Min.Y; y < scaledBc.Bounds().Max.Y; y++ {
		for x := scaledBc.Bounds().Min.X; x < scaledBc.Bounds().Max.X; x++ {
			scaledImg.Set(x, y, scaledBc.At(x, y))
		}
	}

	// 4. Colorise: replace black→elem.Color, white→elem.BgColor
	barCol := MustParseHexColor(elem.Color)
	if IsTransparent(barCol) {
		barCol = color.RGBA{0, 0, 0, 255}
	}
	bgCol := MustParseHexColor(elem.BgColor)

	col := coloriseMonochrome(scaledImg, barCol, bgCol)

	// 5. Blit onto dst
	dstRect := image.Rect(elem.X, elem.Y, elem.X+col.Bounds().Dx(), elem.Y+col.Bounds().Dy())
	draw.Draw(dst, dstRect, col, image.Point{}, draw.Over)
	return nil
}

// coloriseMonochrome replaces near-black pixels with fg and near-white pixels with bg.
// bg with A==0 means transparent (no fill).
func coloriseMonochrome(src *image.NRGBA, fg, bg color.RGBA) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			brightness := (uint16(c.R) + uint16(c.G) + uint16(c.B)) / 3
			if brightness < 128 {
				dst.SetNRGBA(x, y, color.NRGBA{fg.R, fg.G, fg.B, 255})
			} else if !IsTransparent(bg) {
				dst.SetNRGBA(x, y, color.NRGBA{bg.R, bg.G, bg.B, 255})
			}
		}
	}
	return dst
}
