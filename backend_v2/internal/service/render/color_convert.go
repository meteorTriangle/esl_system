package render

import (
	"fmt"
	"image/color"
	"strings"
)

// ParseHexColor parses "#RRGGBB" into color.RGBA.
// "transparent" or "" returns a fully transparent color.
func ParseHexColor(s string) (color.RGBA, error) {
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, "transparent") || s == "" {
		return color.RGBA{0, 0, 0, 0}, nil
	}
	var r, g, b uint8
	if _, err := fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b); err != nil {
		return color.RGBA{}, fmt.Errorf("invalid color format: %q", s)
	}
	return color.RGBA{R: r, G: g, B: b, A: 255}, nil
}

// MustParseHexColor returns transparent on parse failure (safe default — never fills a block with black unexpectedly).
func MustParseHexColor(s string) color.RGBA {
	c, err := ParseHexColor(s)
	if err != nil {
		return color.RGBA{0, 0, 0, 0} // transparent — caller decides fallback
	}
	return c
}

// IsTransparent reports whether c is fully transparent.
func IsTransparent(c color.RGBA) bool { return c.A == 0 }

// IsWhite reports whether c is white (brightness >= threshold).
func IsWhite(c color.RGBA) bool {
	return c.R >= 200 && c.G >= 200 && c.B >= 200
}

// IsRed reports whether c is red (high R, low G/B).
func IsRed(c color.RGBA) bool {
	return c.R >= 160 && c.G < 80 && c.B < 80
}
