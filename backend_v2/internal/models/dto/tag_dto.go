package dto

type TagResponse struct {
	MACAddress string `json:"mac_address"`  // MAC 地址
	TagModelID string `json:"tag_model_id"` // 標籤機型 ID
	ProductID  string `json:"product_id"`   // 產品 ID，若有關聯則回傳，否則為 0
	GatewayID  string `json:"gateway_id"`   // 閘道器 ID，若有關聯則回傳，否則為空字串
	Battery    int    `json:"battery"`      // 電量百分比，0-100
	FWVersion  string `json:"fw_version"`   // 韌體版本
	UpdatedAt  string `json:"updated_at"`   // 最後更新時間，ISO 8601 格式
	ImageURL   string `json:"image_url"`    // 標籤圖片 URL，根據機型提供對應的圖片
}

type TagListResponse struct {
	Total int           `json:"total"` // 總筆數
	Items []TagResponse `json:"items"` // 標籤列表
}

type CreateTagRequest struct {
	MacAddress string `json:"mac_address" binding:"required"`
	GatewayID  string `json:"gateway_id"  binding:"required"`
	ProductID  string `json:"product_id"`
	TemplateID string `json:"template_id" binding:"required"`
	ESLModel   string `json:"esl_model"   binding:"required"` // ← 補上
}

type UpdateTagRequest struct {
	GatewayID  *string `json:"gateway_id"`
	ProductID  *string `json:"product_id"`
	TemplateID *string `json:"template_id"`
	ESLModel   *string `json:"esl_model"` // ← 補上
}
