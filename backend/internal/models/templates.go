package models

import (
	"time"
)

type Template struct {
	ID           string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name         string    `gorm:"type:varchar(255);not null" json:"name"`
	Width        int       `gorm:"type:int;not null" json:"width"`
	Height       int       `gorm:"type:int;not null" json:"height"`
	ColorMode    string    `gorm:"type:varchar(10);not null;default:'BW'" json:"color_mode"` // BW, BWR, BYWR
	PanelModel   string    `gorm:"type:varchar(100);default:''" json:"panel_model"`          // 面板型號
	FontFamily   string    `gorm:"type:varchar(255);default:'NotoSansSC-Regular.ttf'" json:"font_family"` // 字體檔案名稱
	LayoutConfig string    `gorm:"type:text" json:"layout_config"` // JSON 格式的佈局配置
	CreatedAt    time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at"`
}
