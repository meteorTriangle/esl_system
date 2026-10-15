package models

import (
	"encoding/json"
	"fmt"
)

// Layout 對應一個 *.layout.json 檔案。
// 一個 Layout 綁定一種解析度（Width x Height 必須與對應 ESLModel 一致）。
type Layout struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Width        int             `json:"width"`
	Height       int             `json:"height"`
	PanelModel   string          `json:"panel_model"`   // 面板型號（對應 ESLModel.ID）
	LayoutConfig []LayoutElement `json:"layout_config"` // 元素清單
}

// LayoutElement 所有可繪製元素需實作的介面
type LayoutElement interface {
	GetType() string
	GetPosition() (x int, y int)
	GetSize() (width int, height int)
}

// ─── Base ─────────────────────────────────────────────────────────────────────

type LayoutBaseElement struct {
	Type            string `json:"type"`             // "text"|"image"|"barcode"|"qrcode"|"rect"|"line"
	FunctionID      string `json:"function_id"`      // 資料欄位映射 ID
	PreviewValue    string `json:"preview_value"`    // 前端預覽用預設值
	X               int    `json:"x"`
	Y               int    `json:"y"`
	Width           int    `json:"width"`
	Height          int    `json:"height"`
	Align           string `json:"alignment"`        // "left"|"center"|"right"
	BackgroundColor string `json:"background_color"` // "#FFFFFF" 或 "transparent"
}

func (e LayoutBaseElement) GetType() string         { return e.Type }
func (e LayoutBaseElement) GetPosition() (int, int) { return e.X, e.Y }
func (e LayoutBaseElement) GetSize() (int, int)     { return e.Width, e.Height }

// ─── Text ─────────────────────────────────────────────────────────────────────

type LayoutTextElement struct {
	LayoutBaseElement
        Font          string `json:"font"`            // 字體檔名，例如 "NotoSansTC-VariableFont_wght.ttf"
        FontSize      int    `json:"font_size"`       // pt 大小
        FontColor     string `json:"font_color"`      // "#000000"
        Bold          bool   `json:"bold"`
        Italic        bool   `json:"italic"`
        Underline     bool   `json:"underline"`
        // DecimalPlaces formats numeric values before rendering.
        // nil = pass-through (raw string); 0 = integer; 2 = two decimal places.
        DecimalPlaces *int `json:"decimal_places,omitempty"`
}

// ─── Image ────────────────────────────────────────────────────────────────────

type LayoutImageElement struct {
	LayoutBaseElement
	Src string `json:"src"` // 檔名（置於 data/layouts/ 旁）或絕對路徑
}

// ─── Barcode ──────────────────────────────────────────────────────────────────
// 縮放限制：只允許整數倍縮放，禁止插值，保持條碼清晰度。

type LayoutBarcodeElement struct {
	LayoutBaseElement
	// Scale 整數縮放倍數（1, 2, 3…）。
	// 若為 0 則自動選取能填入 Width x Height 的最大整數倍。
	Scale    int    `json:"scale"`
	ShowText bool   `json:"show_text"` // 是否在條碼下方顯示文字
	Color    string `json:"color"`     // 條碼顏色，一般為 "#000000"
	BgColor  string `json:"bg_color"`  // 背景顏色，一般為 "#FFFFFF"
}

// ─── QR Code ──────────────────────────────────────────────────────────────────
// 縮放限制：只允許整數倍縮放，禁止插值。

type LayoutQRCodeElement struct {
	LayoutBaseElement
	// Scale 整數縮放倍數。若為 0 則自動選取最大整數倍。
	Scale   int    `json:"scale"`
	Color   string `json:"color"`    // "#000000"
	BgColor string `json:"bg_color"` // "#FFFFFF"
}

// ─── Rect ─────────────────────────────────────────────────────────────────────

type LayoutRectElement struct {
	LayoutBaseElement
	FillColor   string `json:"fill_color"`   // 填充顏色，"transparent" 表示不填充
	BorderColor string `json:"border_color"` // 邊框顏色
	BorderWidth int    `json:"border_width"` // 邊框寬度（px），0 表示無邊框
}

// ─── Line ─────────────────────────────────────────────────────────────────────

type LayoutLineElement struct {
	LayoutBaseElement
	X2        int    `json:"x2"`         // 終點 X（起點由 X, Y 定義）
	Y2        int    `json:"y2"`         // 終點 Y
	Color     string `json:"color"`      // "#000000"
	LineWidth int    `json:"line_width"` // 線條寬度（px），最小 1
}

// ─── JSON 自訂反序列化 ─────────────────────────────────────────────────────────

func (l *Layout) UnmarshalJSON(data []byte) error {
	type Alias Layout
	aux := &struct {
		RawLayoutConfig []json.RawMessage `json:"layout_config"`
		*Alias
	}{Alias: (*Alias)(l)}

	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}

	for _, raw := range aux.RawLayoutConfig {
		var base struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &base); err != nil {
			return err
		}
		switch base.Type {
		case "text":
			var e LayoutTextElement
			if err := json.Unmarshal(raw, &e); err != nil {
				return err
			}
			l.LayoutConfig = append(l.LayoutConfig, e)
		case "image":
			var e LayoutImageElement
			if err := json.Unmarshal(raw, &e); err != nil {
				return err
			}
			l.LayoutConfig = append(l.LayoutConfig, e)
		case "barcode":
			var e LayoutBarcodeElement
			if err := json.Unmarshal(raw, &e); err != nil {
				return err
			}
			l.LayoutConfig = append(l.LayoutConfig, e)
		case "qrcode":
			var e LayoutQRCodeElement
			if err := json.Unmarshal(raw, &e); err != nil {
				return err
			}
			l.LayoutConfig = append(l.LayoutConfig, e)
		case "rect":
			var e LayoutRectElement
			if err := json.Unmarshal(raw, &e); err != nil {
				return err
			}
			l.LayoutConfig = append(l.LayoutConfig, e)
		case "line":
			var e LayoutLineElement
			if err := json.Unmarshal(raw, &e); err != nil {
				return err
			}
			l.LayoutConfig = append(l.LayoutConfig, e)
		default:
			return fmt.Errorf("未知的 layout element type: %s", base.Type)
		}
	}
	return nil
}
