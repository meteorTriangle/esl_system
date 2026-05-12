package dto

import "time"

type CreateGatewayRequest struct {
	Name        string `json:"name"       binding:"required"`
	IPAddress   string `json:"ip_address" binding:"required"`
	Description string `json:"description"`
}

type UpdateGatewayRequest struct {
	Name        string `json:"name"       binding:"required"`
	IPAddress   string `json:"ip_address"`
	Description string `json:"description"`
}

type GatewayResponse struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	IPAddress  string     `json:"ip_address"`
	Status     string     `json:"status"` // online / offline
	LastSeenAt *time.Time `json:"last_seen_at"`
	CreatedAt  time.Time  `json:"created_at"`
	TagCount   int        `json:"tag_count"` // ← 新增，由 Service 層填入
}

type GatewayListResponse struct {
	Total int               `json:"total"` // 總筆數
	Items []GatewayResponse `json:"items"` // 閘道列表
}
