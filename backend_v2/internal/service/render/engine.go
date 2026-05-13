package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"esl_backend/internal/models"
	"esl_backend/internal/repository"
)

// Engine is the layout render pipeline.
type Engine struct {
	fontRepo  repository.FontFileRepository
	layoutDir string
}

func NewEngine(fontRepo repository.FontFileRepository, layoutDir string) *Engine {
	return &Engine{fontRepo: fontRepo, layoutDir: layoutDir}
}

// renderToCanvas is the shared internal drawing step. Returns the canvas and resolved colorMode.
func (e *Engine) renderToCanvas(layout *models.Layout, eslModel *models.ESLModel, data map[string]string, colorMode string) (*image.NRGBA, string, error) {
	if layout.Width == 0 || layout.Height == 0 {
		return nil, "", fmt.Errorf("render: layout %q has zero dimensions", layout.ID)
	}
	if eslModel != nil {
		if layout.Width != eslModel.Width || layout.Height != eslModel.Height {
			return nil, "", fmt.Errorf(
				"render: layout %q resolution %dx%d does not match ESL model %q %dx%d",
				layout.ID, layout.Width, layout.Height,
				eslModel.ID, eslModel.Width, eslModel.Height,
			)
		}
		if colorMode == "" {
			colorMode = eslModel.ColorMode
		}
	}
	if colorMode == "" {
		colorMode = "BW"
	}
	canvas := image.NewNRGBA(image.Rect(0, 0, layout.Width, layout.Height))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
	for _, elem := range layout.LayoutConfig {
		if err := e.drawElement(canvas, elem, data); err != nil {
			_ = err // continue on element errors
		}
	}
	return canvas, colorMode, nil
}

// Render renders the layout to ESL binary format.
// The canvas is rotated 90° clockwise before encoding because the physical
// e-paper panel is mounted with its long axis vertical (152 wide × 296 tall)
// while the layout coordinate system is 296×152.
func (e *Engine) Render(layout *models.Layout, eslModel *models.ESLModel, data map[string]string, colorMode string) ([]byte, error) {
	canvas, cm, err := e.renderToCanvas(layout, eslModel, data, colorMode)
	if err != nil {
		return nil, err
	}
	return EncodeESL(Rotate90CW(canvas), cm), nil
}

// RenderCanvas renders to an NRGBA image without ESL encoding — used for PNG preview.
func (e *Engine) RenderCanvas(layout *models.Layout, eslModel *models.ESLModel, data map[string]string, colorMode string) (*image.NRGBA, string, error) {
	return e.renderToCanvas(layout, eslModel, data, colorMode)
}

// RenderPreview renders using preview_value fields (no live data).
func (e *Engine) RenderPreview(layout *models.Layout, eslModel *models.ESLModel, colorMode string) ([]byte, error) {
	return e.Render(layout, eslModel, nil, colorMode)
}

func (e *Engine) drawElement(canvas *image.NRGBA, elem models.LayoutElement, data map[string]string) error {
	switch el := elem.(type) {
	case models.LayoutTextElement:
		if data != nil {
			if v, ok := data[el.FunctionID]; ok {
				el.PreviewValue = v
			}
		}
		return DrawText(canvas, el, e.fontRepo)
	case models.LayoutImageElement:
		return DrawImage(canvas, el, e.layoutDir)
	case models.LayoutBarcodeElement:
		if data != nil {
			if v, ok := data[el.FunctionID]; ok {
				el.PreviewValue = v
			}
		}
		return DrawBarcode(canvas, el)
	case models.LayoutQRCodeElement:
		if data != nil {
			if v, ok := data[el.FunctionID]; ok {
				el.PreviewValue = v
			}
		}
		return DrawQRCode(canvas, el)
	case models.LayoutRectElement:
		DrawRect(canvas, el)
	case models.LayoutLineElement:
		DrawLine(canvas, el)
	}
	return nil
}
