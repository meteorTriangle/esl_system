package models

import (
	"time"
)

type Gateway struct {
	ID         string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	IPAddress  string     `gorm:"type:varchar(45);not null;unique" json:"ip_address"`
	Name       string     `gorm:"type:varchar(255);not null" json:"name"`
	Status     string     `gorm:"type:varchar(50);not null;default:'offline'" json:"status"`
	LastSeenAt *time.Time `gorm:"type:timestamp" json:"last_seen_at"`
	CreatedAt  time.Time  `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at"`
}
