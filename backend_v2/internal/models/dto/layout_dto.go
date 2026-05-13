package dto

import "encoding/json"

type CreateLayoutRequest struct {
	Name        string `json:"name" binding:"required"`             // 佈局名稱，必填
	Description string `json:"description"`                         // 佈局描述，選填
	ESLModelID  string `json:"esl_model_id" binding:"required"`     // ESL 模型 ID，必填
	TemplateURL string `json:"template_url" binding:"required,url"` // 佈局模板 URL，必填且需為有效的 URL 格式
}

type UpdateLayoutRequest struct {
	Name        *string `json:"name"`                                 // 佈局名稱，選填
	Description *string `json:"description"`                          // 佈局描述，選填
	ESLModelID  *string `json:"esl_model_id"`                         // ESL 模型 ID，選填
	TemplateURL *string `json:"template_url" binding:"omitempty,url"` // 佈局模板 URL，選填且需為有效的 URL 格式
}

type LayoutResponse struct {
	ID          string `json:"id"`           // 佈局 ID
	Name        string `json:"name"`         // 佈局名稱
	Description string `json:"description"`  // 佈局描述
	ESLModelID  string `json:"esl_model_id"` // ESL 模型 ID
	TemplateURL string `json:"template_url"` // 佈局模板 URL
	UpdatedAt   string `json:"updated_at"`   // 最後更新時間，ISO 8601 格式
	CreatedAt   string `json:"created_at"`   // 建立時間，ISO 8601 格式
}

type LayoutListResponse struct {
	Total int              `json:"total"` // 總筆數
	Items []LayoutResponse `json:"items"` // 佈局列表
}

type LayoutPreviewRequest struct {
	ProductID    *int                   `json:"product_id"` // 若帶入則用真實商品資料渲染，否則用 preview_value
	ColorMode    *string                `json:"color_mode"` // 可覆寫 ESLModel 預設色彩模式
	Data         map[string]string      `json:"data"`       // 直接帶入 product field 覆寫
	LayoutConfig []json.RawMessage      `json:"layout_config"` // 可選：前端目前的元素清單，覆寫 DB 版本
}
