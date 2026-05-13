package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"sync"

	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"

	"esl_backend/internal/models"
	"esl_backend/internal/repository"
)

var (
	fontCache   = map[string]*truetype.Font{}
	fontCacheMu sync.RWMutex
)

// DrawText renders a text element onto dst. No antialiasing (HintingNone).
func DrawText(dst *image.NRGBA, elem models.LayoutTextElement, fontRepo repository.FontFileRepository) error {
	// Background fill
	if bg := MustParseHexColor(elem.BackgroundColor); !IsTransparent(bg) {
		bgRect := image.Rect(elem.X, elem.Y, elem.X+elem.Width, elem.Y+elem.Height)
		draw.Draw(dst, bgRect, image.NewUniform(bg), image.Point{}, draw.Over)
	}

	if elem.PreviewValue == "" && elem.FunctionID == "" {
		return nil
	}

	text := elem.PreviewValue

	if elem.Font == "" {
		return nil
	}

	tf, err := loadFont(elem.Font, fontRepo)
	if err != nil {
		return fmt.Errorf("draw_text: load font %q: %w", elem.Font, err)
	}

	fg := MustParseHexColor(elem.FontColor)
	if IsTransparent(fg) {
		fg = color.RGBA{0, 0, 0, 255}
	}

	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(tf)
	c.SetFontSize(float64(elem.FontSize))
	c.SetClip(image.Rect(elem.X, elem.Y, elem.X+elem.Width, elem.Y+elem.Height))
	c.SetDst(dst)
	c.SetSrc(image.NewUniform(color.RGBA{fg.R, fg.G, fg.B, fg.A}))
	c.SetHinting(font.HintingNone) // no antialiasing

	pt := freetype.Pt(elem.X, elem.Y+int(c.PointToFixed(float64(elem.FontSize))>>6))

	if elem.Bold {
		// Simulate bold by drawing at multiple sub-pixel offsets (pixel-exact)
		for _, dx := range []int{0, 1} {
			for _, dy := range []int{0, 1} {
				_, _ = c.DrawString(text, freetype.Pt(elem.X+dx, pt.Y.Round()+dy))
			}
		}
	} else {
		_, err = c.DrawString(text, pt)
		if err != nil {
			return fmt.Errorf("draw_text: DrawString: %w", err)
		}
	}

	// Underline: draw a 1px horizontal line below the baseline
	if elem.Underline {
		baseline := pt.Y.Round()
		for x := elem.X; x < elem.X+elem.Width; x++ {
			dst.SetNRGBA(x, baseline+2, color.NRGBA{fg.R, fg.G, fg.B, 255})
		}
	}

	return nil
}

func loadFont(name string, repo repository.FontFileRepository) (*truetype.Font, error) {
	fontCacheMu.RLock()
	if f, ok := fontCache[name]; ok {
		fontCacheMu.RUnlock()
		return f, nil
	}
	fontCacheMu.RUnlock()

	data, err := repo.GetBytes(name)
	if err != nil {
		return nil, err
	}
	f, err := freetype.ParseFont(data)
	if err != nil {
		return nil, err
	}

	fontCacheMu.Lock()
	fontCache[name] = f
	fontCacheMu.Unlock()
	return f, nil
}
