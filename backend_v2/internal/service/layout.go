package service

import (
	// "image"
	// "image/draw"
	// "image/png"
	"esl_backend/internal/models"
	// "esl_backend/internal/service/layout"
)

type LayoutService struct {
	layouts models.Layout
	layoutsData interface{}
}

func CreateLayoutService(layouts models.Layout, data interface{}) *LayoutService {
	return &LayoutService{
		layouts: layouts,
		layoutsData: data,
	}
}

// func (s *LayoutService) RenderLayout() ([]byte, error) {
// 	// create a blank canvas
// 	canvas := image.NewRGBA(image.Rect(0, 0, s.layouts.Width, s.layouts.Height))
// 	// iterate through layout elements and draw them on the canvas
// 	for _, element := range s.layouts.LayoutConfig {
// 		switch element.GetType() {
// 		case "text":
// 			// draw text element
// 			textElement := element.(models.LayoutTextElement)
// 			drawText(canvas, textElement, s.layoutsData)
// 		case "image":
// 			// draw image element
// 			imageElement := element.(models.LayoutImageElement)
// 			// drawImage(canvas, imageElement, s.layoutsData)
// 		}
// 	}
// 	// convert canvas to byte array and return

// 	return nil, nil
// }
