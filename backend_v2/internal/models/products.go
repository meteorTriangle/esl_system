package models

import (
	"time"
)

type Product struct {
	ID                int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name              string    `gorm:"type:varchar(255);not null" json:"name"`
	Description       string    `gorm:"type:varchar(255)" json:"description"`
	Price             float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	OriginalPrice     float64   `gorm:"type:decimal(10,2)" json:"original_price"`
	DiscountPatternID string    `gorm:"type:json" json:"discount_pattern_id"` // 儲存適用的折扣模式 ID，可以是單一 ID 或多個 ID 的 JSON 陣列
	Barcode           string    `gorm:"type:varchar(100)" json:"barcode"`
	StockStatus       string    `gorm:"type:varchar(50);default:'sufficient'" json:"stock_status"`
	ExtraData         string    `gorm:"type:json" json:"extra_data"` // 儲存其他額外資訊的 JSON 字串
	UpdatedAt         time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"updated_at"`
	CreatedAt         time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at"`
}
