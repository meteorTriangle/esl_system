package models

type ESLModel struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	ColorMode string `json:"color_mode"` // BW / BWR / BWYR
	PanelSize string `json:"panel_size"` // 英吋，例如 "2.66"
}
