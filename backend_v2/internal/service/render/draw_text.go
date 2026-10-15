package render

import (
"fmt"
"image"
"image/color"
"image/draw"
"strconv"
"sync"

"github.com/golang/freetype"
"github.com/golang/freetype/truetype"
"golang.org/x/image/font"
"golang.org/x/image/math/fixed"

"esl_backend/internal/models"
"esl_backend/internal/repository"
)

var (
fontCache   = map[string]*truetype.Font{}
fontCacheMu sync.RWMutex
)

// measureText returns the pixel-width advance of text at the given font/size.
func measureText(tf *truetype.Font, fontSize float64, text string) int {
face := truetype.NewFace(tf, &truetype.Options{
Size:    fontSize,
DPI:     72,
Hinting: font.HintingNone,
})
defer face.Close()

var width fixed.Int26_6
var prev rune
hasPrev := false
for _, r := range text {
adv, ok := face.GlyphAdvance(r)
if !ok {
continue
}
if hasPrev {
width += face.Kern(prev, r)
}
width += adv
prev, hasPrev = r, true
}
return width.Round()
}

// DrawText renders a text element onto dst. No antialiasing (HintingNone).
// Supports:
//   - alignment: "left" (default) | "center" | "right"
//   - decimal_places: nil = raw value; >=0 = format numeric value to N decimals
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

// Apply decimal_places formatting: only when the value is parseable as float.
if elem.DecimalPlaces != nil && *elem.DecimalPlaces >= 0 {
if f, err := strconv.ParseFloat(text, 64); err == nil {
text = strconv.FormatFloat(f, 'f', *elem.DecimalPlaces, 64)
}
}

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

// Compute draw origin X based on alignment.
drawX := elem.X
switch elem.Align {
case "center":
tw := measureText(tf, float64(elem.FontSize), text)
drawX = elem.X + (elem.Width-tw)/2
if drawX < elem.X {
drawX = elem.X
}
case "right":
tw := measureText(tf, float64(elem.FontSize), text)
drawX = elem.X + elem.Width - tw
if drawX < elem.X {
drawX = elem.X
}
}

c := freetype.NewContext()
c.SetDPI(72)
c.SetFont(tf)
c.SetFontSize(float64(elem.FontSize))
c.SetClip(image.Rect(elem.X, elem.Y, elem.X+elem.Width, elem.Y+elem.Height))
c.SetDst(dst)
c.SetSrc(image.NewUniform(color.RGBA{fg.R, fg.G, fg.B, fg.A}))
c.SetHinting(font.HintingNone)

pt := freetype.Pt(drawX, elem.Y+int(c.PointToFixed(float64(elem.FontSize))>>6))

if elem.Bold {
// Simulate bold by drawing at multiple sub-pixel offsets (pixel-exact).
for _, dx := range []int{0, 1} {
for _, dy := range []int{0, 1} {
_, _ = c.DrawString(text, freetype.Pt(drawX+dx, pt.Y.Round()+dy))
}
}
} else {
_, err = c.DrawString(text, pt)
if err != nil {
return fmt.Errorf("draw_text: DrawString: %w", err)
}
}

// Underline: draw a 1px horizontal line below the baseline.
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
