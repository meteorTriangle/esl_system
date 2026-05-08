package file

import (
	"fmt"
	"os"
	"path/filepath"
)

const fontDir = "data/fonts/"

// GetFontFilePath returns the full path of a font file given its name
func GetFontFilePath(fontName string) (string, error) {
	fontPath := filepath.Join(fontDir, fontName)
	if _, err := os.Stat(fontPath); os.IsNotExist(err) {
		return "", fmt.Errorf("font file not found: %s", fontPath)
	}
	return fontPath, nil
}

// ListAvailableFonts lists all font files available in the font directory
func ListAvailableFonts() ([]string, error) {
	files, err := os.ReadDir(fontDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read font directory: %v", err)
	}

	var fonts []string
	for _, file := range files {
		if !file.IsDir() {
			fonts = append(fonts, file.Name())
		}
	}
	return fonts, nil
}

func GetFontsByNames(fontName string) ([]byte, error) {
	//check the Fonts is avalible
	fontPath, err := GetFontFilePath(fontName)
	if err != nil {
		return nil, err
	}
	fontData, err := os.ReadFile(fontPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read font file: %v", err)
	}
	return fontData, nil	
}

func SaveFontFile(fontName string, fontData []byte) error {
	fontPath := filepath.Join(fontDir, fontName)
	err := os.WriteFile(fontPath, fontData, 0644)
	if err != nil {
		return fmt.Errorf("failed to save font file: %v", err)
	}
	return nil
}
