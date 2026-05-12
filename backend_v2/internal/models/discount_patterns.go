package models

import (
	"time"
)

type DiscountPattern struct {
	ID                string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name              string    `gorm:"type:varchar(100);not null" json:"name"`
	Description       string    `gorm:"type:varchar(255)" json:"description"`
	PatternArgs       string    `gorm:"type:json" json:"pattern_args"`       // 儲存具體的折扣參數，例如 percentage 的折扣率，bogo 的買幾送幾等
	DiscountTimeframe string    `gorm:"type:json" json:"discount_timeframe"` // 儲存折扣的有效時間範圍，例如開始和結束時間
	CreatedAt         time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at"`
}
