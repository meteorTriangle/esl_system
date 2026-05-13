package render

import (
	"image"
	"image/color"
	"image/draw"

	"esl_backend/internal/models"
)

// DrawRect fills and/or outlines a rectangle on dst. No antialiasing.
func DrawRect(dst *image.NRGBA, elem models.LayoutRectElement) {
	fill := MustParseHexColor(elem.FillColor)
	borderCol := MustParseHexColor(elem.BorderColor)
	bw := elem.BorderWidth

	x, y := elem.X, elem.Y
	w, h := elem.Width, elem.Height

	// Fill interior
	if !IsTransparent(fill) {
		fillR := image.Rect(x, y, x+w, y+h)
		draw.Draw(dst, fillR, image.NewUniform(fill), image.Point{}, draw.Over)
	}

	// Border (pixel-exact, no antialiasing)
	if bw > 0 && !IsTransparent(borderCol) {
		drawHLine(dst, x, y, w, bw, borderCol)
		drawHLine(dst, x, y+h-bw, w, bw, borderCol)
		drawVLine(dst, x, y, h, bw, borderCol)
		drawVLine(dst, x+w-bw, y, h, bw, borderCol)
	}
}

func drawHLine(dst *image.NRGBA, x, y, width, thick int, c color.RGBA) {
	for dy := 0; dy < thick; dy++ {
		for dx := 0; dx < width; dx++ {
			dst.SetNRGBA(x+dx, y+dy, color.NRGBA{c.R, c.G, c.B, c.A})
		}
	}
}

func drawVLine(dst *image.NRGBA, x, y, height, thick int, c color.RGBA) {
	for dx := 0; dx < thick; dx++ {
		for dy := 0; dy < height; dy++ {
			dst.SetNRGBA(x+dx, y+dy, color.NRGBA{c.R, c.G, c.B, c.A})
		}
	}
}
