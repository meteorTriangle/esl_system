package models

import (
	"time"
)

type Tag struct {
	MacAddress      string     `gorm:"primaryKey;type:varchar(50)" json:"mac_address"`
	GatewayID       string     `gorm:"type:varchar(36);not null" json:"gateway_id"`
	ProductID       *string    `gorm:"type:varchar(255)" json:"product_id"`
	TemplateID      string     `gorm:"type:varchar(36);not null" json:"template_id"`
	EslModel        string     `gorm:"type:varchar(50);not null" json:"esl_model_id"`
	ScreenSize      string     `gorm:"type:varchar(50);not null;default:''" json:"screen_size"`
	ColorType       string     `gorm:"type:varchar(50);not null;default:''" json:"color_type"`
	BatteryVoltage  float32    `gorm:"type:float" json:"battery_voltage"`
	RefreshCount    int        `gorm:"type:int;default:0" json:"refresh_count"`
	FirmwareVersion string     `gorm:"type:varchar(50)" json:"firmware_version"`
	CurrentImageURL string     `gorm:"type:text" json:"current_image_url"`
	SyncStatus      string     `gorm:"type:varchar(50);default:'pending'" json:"sync_status"`
	LastRefreshAt   *time.Time `gorm:"type:timestamp" json:"last_refresh_at"`
	LastHeartbeatAt *time.Time `gorm:"type:timestamp" json:"last_heartbeat_at"`
}
