package file

import (
	"encoding/json"
	"esl_backend/internal/models"
	"os"
	"path/filepath"
	"strings"
)

// get all layouts
func GetAllLayouts() ([]models.Layout, error) {
	layouts := []models.Layout{}
	layoutDir := "data/layouts/"
	layoutfileSuffix := ".layout.json"
	err := filepath.Walk(layoutDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(filepath.Base(path), layoutfileSuffix) {
			layoutData, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var layout models.Layout
			err = json.Unmarshal(layoutData, &layout)
			if err != nil {
				return err
			}
			layouts = append(layouts, layout)
		}
		return nil
	})
	return layouts, err
}

//get layout image by filename
func GetLayoutImage(filename string) ([]byte, error) {
	imagePath := filepath.Join("data/layouts/", filename)
	return os.ReadFile(imagePath)
}