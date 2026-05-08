package layout

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	// "image/png"

	"esl_backend/internal/models"
	"esl_backend/internal/repository/file"

	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
)

func drawText(canvas *image.RGBA, element models.LayoutTextElement, data interface{}) error{
	// get text content from data using element's function ID
	textContent, err := GetFunctionData(data, element.FunctionID)
	if err != nil {
		fmt.Printf("Error getting text content: %v\n", err)
		return err
	}
	// load font
	fontBytes, err := file.GetFontsByNames(element.Font)
	if err != nil {
		fmt.Printf("Error loading font: %v\n", err)
		return err
	}
	f, err := truetype.Parse(fontBytes)
	if err != nil {
		fmt.Printf("Error parsing font: %v\n", err)
		return err
	}
	// get background color
	background_color, err := ColorStringToRGB(element.BackgroundColor)
	if err != nil {
		fmt.Printf("Error converting background color: %v\n", err)
		return err
	}
	bgColor := color.RGBA{R: background_color[0], G: background_color[1], B: background_color[2], A: 255}
	// create a freetype context for drawing text
	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(f)
	c.SetFontSize(float64(element.FontSize))
	c.SetClip(canvas.Bounds())
	c.SetDst(canvas)
	RGB, err := ColorStringToRGB(element.Color)
	if err != nil {
		fmt.Printf("Error converting color: %v\n", err)
		return err
	}
	textcolor := color.RGBA{R: RGB[0], G: RGB[1], B: RGB[2], A: 255}
	c.SetSrc(image.NewUniform(textcolor))
	// draw the text on the canvas at the specified position
	pt := freetype.Pt(element.X, element.Y+int(c.PointToFixed(float64(element.FontSize))>>6))
	_, err = c.DrawString(textContent, pt)
	if err != nil {
		fmt.Printf("Error drawing text: %v\n", err)
		return err
	}
	canvasRect := image.Rect(element.X, element.Y, element.X+element.Width, element.Y+element.Height)
	draw.Draw(canvas, canvasRect, image.NewUniform(bgColor), image.Point{}, draw.Over)
	return nil
}