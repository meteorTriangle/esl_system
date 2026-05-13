package render

import (
	"image"
	"image/color"

	"esl_backend/internal/models"
)

// DrawLine draws a straight line using Bresenham's algorithm (no antialiasing).
func DrawLine(dst *image.NRGBA, elem models.LayoutLineElement) {
	c := MustParseHexColor(elem.Color)
	nc := color.NRGBA{c.R, c.G, c.B, c.A}
	lw := elem.LineWidth
	if lw < 1 {
		lw = 1
	}
	bresenham(dst, elem.X, elem.Y, elem.X2, elem.Y2, lw, nc)
}

// bresenham draws a thick line without antialiasing.
func bresenham(dst *image.NRGBA, x0, y0, x1, y1, width int, c color.NRGBA) {
	dx := abs(x1 - x0)
	dy := abs(y1 - y0)
	sx := sign(x1 - x0)
	sy := sign(y1 - y0)
	err := dx - dy
	half := width / 2

	for {
		for ox := -half; ox < width-half; ox++ {
			for oy := -half; oy < width-half; oy++ {
				dst.SetNRGBA(x0+ox, y0+oy, c)
			}
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sign(x int) int {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}
