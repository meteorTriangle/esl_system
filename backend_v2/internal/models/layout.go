package models

import (
	"encoding/json"
	"fmt"
)

type Layout struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Width        int             `json:"width"`
	Height       int             `json:"height"`
	PanelModel   string          `json:"panel_model"`   // 面板型號
	LayoutConfig []LayoutElement `json:"layout_config"` // JSON 格式的佈局配置
}

type LayoutElement interface {
	GetType() string
	GetPosition() (x int, y int)
	GetSize() (width int, height int)
	// GetTextElement() *LayoutTextElement
	// GetImageElement() *LayoutImageElement
}

type LayoutBaseElement struct {
	Type            string `json:"type"`             // "text" 或 "image"
	FunctionID      string `json:"function_id"`      // 功能 ID，用於對映資料欄位，例如：product_name
	PreviewValue    string `json:"preview_value"`    // 預覽值，用於前端預覽
	X               int    `json:"x"`                // x座標
	Y               int    `json:"y"`                // y座標
	Width           int    `json:"width"`            // 元素寬度
	Height          int    `json:"height"`           // 元素高度
	Align           string `json:"alignment"`        // 對齊方式，例如：left, center, right
	BackgroundColor string `json:"background_color"` // 背景顏色，例如：#FFFFFF
}

func (e LayoutBaseElement) GetType() string {
	return e.Type
}

func (e LayoutBaseElement) GetPosition() (x int, y int) {
	return e.X, e.Y
}

func (e LayoutBaseElement) GetSize() (width int, height int) {
	return e.Width, e.Height
}

// func (e LayoutTextElement) GetTextElement() *LayoutTextElement {
// 	return &e
// }

// func (e LayoutImageElement) GetImageElement() *LayoutImageElement {
// 	return &e
// }

type LayoutTextElement struct {
	LayoutBaseElement
	Color     string `json:"color"`      // 字體顏色，例如：#000000
	Font      string `json:"font"`       // 字體，例如：NotoSansSC-Regular.ttf
	FontSize  int    `json:"font_size"`  // 字體大小
	FontColor string `json:"font_color"` // 字體顏色，例如：#000000
	// Src string `json:"src"` // 圖片或QR碼的來源，例如：URL或base64編碼
	Bold      bool `json:"bold"`      // 是否加粗
	Italic    bool `json:"italic"`    // 是否斜體
	Underline bool `json:"underline"` // 是否底線
}

type LayoutImageElement struct {
	LayoutBaseElement
	Src string `json:"src"` // 圖片或QR碼的來源，例如：URL或base64編碼
}

// 為 Layout 實作自訂的反序列化邏輯
func (l *Layout) UnmarshalJSON(data []byte) error {
	// 1. 定義一個 Alias 來避免遞迴呼叫 UnmarshalJSON
	type Alias Layout

	// 2. 使用一個暫存結構，將 LayoutConfig 宣告為 []json.RawMessage 延遲解析
	aux := &struct {
		RawLayoutConfig []json.RawMessage `json:"layout_config"`
		*Alias
	}{
		Alias: (*Alias)(l),
	}

	// 解析最外層的 JSON
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// 3. 手動處理每一筆 layout_config
	for _, raw := range aux.RawLayoutConfig {
		// 先解析出 Type 欄位來判斷型別
		var base struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &base); err != nil {
			return err
		}

		// 4. 根據 Type 實例化具體的 Struct
		switch base.Type {
		case "text":
			var textElem LayoutTextElement
			if err := json.Unmarshal(raw, &textElem); err != nil {
				return err
			}
			l.LayoutConfig = append(l.LayoutConfig, textElem)

		case "image":
			var imageElem LayoutImageElement
			if err := json.Unmarshal(raw, &imageElem); err != nil {
				return err
			}
			l.LayoutConfig = append(l.LayoutConfig, imageElem)

		default:
			return fmt.Errorf("未知的 layout element type: %s", base.Type)
		}
	}

	return nil
}
