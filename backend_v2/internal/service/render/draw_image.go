package render

import (
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"

	"esl_backend/internal/models"
)

// DrawImage blits a source image file onto dst at the element position.
// Scaling uses nearest-neighbour (integer factor); no antialiasing.
// dataDir should point to the directory containing layout asset files.
func DrawImage(dst *image.NRGBA, elem models.LayoutImageElement, dataDir string) error {
	srcPath := elem.Src
	if !filepath.IsAbs(srcPath) {
		srcPath = filepath.Join(dataDir, srcPath)
	}
	f, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("draw_image: open %q: %w", srcPath, err)
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return fmt.Errorf("draw_image: decode %q: %w", srcPath, err)
	}

	sb := src.Bounds()
	scale := MaxIntegerScale(sb.Dx(), sb.Dy(), elem.Width, elem.Height)
	scaled := NearestNeighborScale(src, scale)

	dstRect := image.Rect(elem.X, elem.Y, elem.X+scaled.Bounds().Dx(), elem.Y+scaled.Bounds().Dy())
	draw.Draw(dst, dstRect, scaled, image.Point{}, draw.Over)
	return nil
}
