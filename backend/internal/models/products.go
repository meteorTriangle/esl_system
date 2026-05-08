package models

import (
	"time"
)

type DiscountPattern struct {
	ID          int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	Description string    `gorm:"type:varchar(255)" json:"description"`
	PatternType string    `gorm:"type:varchar(50);not null" json:"pattern_type"`
	CreatedAt   time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at"`
}

type Product struct {
	ID                string    `gorm:"primaryKey;type:varchar(100)" json:"id"`
	Name              string    `gorm:"type:varchar(255);not null" json:"name"`
	Price             float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	OriginalPrice     *float64  `gorm:"type:decimal(10,2)" json:"original_price"`
	DiscountPatternID *int      `gorm:"type:int" json:"discount_pattern_id"`
	Barcode           string    `gorm:"type:varchar(100)" json:"barcode"`
	StockStatus       string    `gorm:"type:varchar(50);default:'sufficient'" json:"stock_status"`
	ExtraData         string    `gorm:"type:json" json:"extra_data"` // using string or map for JSON
	UpdatedAt         time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"updated_at"`
}
