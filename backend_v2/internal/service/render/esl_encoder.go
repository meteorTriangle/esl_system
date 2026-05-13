package render

import (
	"bytes"
	"image"
)

// EncodeESL converts an RGBA image into the ESL binary bitmap format.
//
// BW  (colorMode="BW") : one bit-plane (black=0, white=1) packed MSB-first.
// BWR (colorMode="BWR"): two bit-planes – first BW, then red-plane (red=1).
//
// Rows are top-to-bottom, columns left-to-right.
// Each row is padded to a full byte boundary.
func EncodeESL(img image.Image, colorMode string) []byte {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	buf := new(bytes.Buffer)

	// ── Black / White plane ────────────────────────────────────────────────
	for y := 0; y < h; y++ {
		var cur byte
		var bit uint
		for x := 0; x < w; x++ {
			r16, g16, b16, _ := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			// 16-bit → 8-bit
			r8 := uint8(r16 >> 8)
			g8 := uint8(g16 >> 8)
			b8 := uint8(b16 >> 8)
			brightness := (uint16(r8) + uint16(g8) + uint16(b8)) / 3
			var v byte
			if brightness >= 128 {
				v = 1 // white
			}
			cur |= v << (7 - bit)
			bit++
			if bit == 8 {
				buf.WriteByte(cur)
				cur, bit = 0, 0
			}
		}
		if bit > 0 {
			buf.WriteByte(cur)
		}
	}

	// ── Red plane (BWR only) ────────────────────────────────────────────────
	if colorMode == "BWR" {
		for y := 0; y < h; y++ {
			var cur byte
			var bit uint
			for x := 0; x < w; x++ {
				r16, g16, b16, _ := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
				r8 := uint8(r16 >> 8)
				g8 := uint8(g16 >> 8)
				b8 := uint8(b16 >> 8)
				var v byte
				if r8 >= 160 && g8 < 80 && b8 < 80 {
					v = 1
				}
				cur |= v << (7 - bit)
				bit++
				if bit == 8 {
					buf.WriteByte(cur)
					cur, bit = 0, 0
				}
			}
			if bit > 0 {
				buf.WriteByte(cur)
			}
		}
	}

	return buf.Bytes()
}
