package render

import "image"

// NearestNeighborScale scales src by an integer factor using nearest-neighbour
// (no antialiasing, no interpolation).  factor must be >= 1.
func NearestNeighborScale(src image.Image, factor int) *image.NRGBA {
	if factor < 1 {
		factor = 1
	}
	sb := src.Bounds()
	dstW := sb.Dx() * factor
	dstH := sb.Dy() * factor
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		for x := 0; x < dstW; x++ {
			dst.Set(x, y, src.At(sb.Min.X+x/factor, sb.Min.Y+y/factor))
		}
	}
	return dst
}

// MaxIntegerScale returns the largest integer k >= 1 such that
// srcW*k <= maxW && srcH*k <= maxH.
func MaxIntegerScale(srcW, srcH, maxW, maxH int) int {
	if srcW <= 0 || srcH <= 0 {
		return 1
	}
	k := 1
	for (srcW*(k+1)) <= maxW && (srcH*(k+1)) <= maxH {
		k++
	}
	return k
}

// Rotate90CW rotates an image 90 degrees clockwise.
// Input  W×H  →  Output  H×W
// Used to convert the layout canvas (landscape 296×152) to the physical
// e-paper orientation (portrait 152×296) before ESL encoding.
func Rotate90CW(src *image.NRGBA) *image.NRGBA {
	sb := src.Bounds()
	srcW := sb.Dx()
	srcH := sb.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, srcH, srcW))
	for y := 0; y < srcH; y++ {
		for x := 0; x < srcW; x++ {
			// CW: dst(srcH-1-y, x) = src(x, y)
			dst.SetNRGBA(srcH-1-y, x, src.NRGBAAt(sb.Min.X+x, sb.Min.Y+y))
		}
	}
	return dst
}
