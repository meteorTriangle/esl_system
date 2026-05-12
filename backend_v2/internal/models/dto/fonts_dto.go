package dto

type CreateFontsRequest struct {
	Name        string `json:"name" binding:"required"`    // 字體名稱，必填
	Description string `json:"description"`                // 字體描述，選填
	URL         string `json:"url" binding:"required,url"` // 字體檔案 URL，必填且需為有效的 URL 格式
}

type UpdateFontsRequest struct {
	Name        *string `json:"name"`                        // 字體名稱，選填
	Description *string `json:"description"`                 // 字體描述，選填
	URL         *string `json:"url" binding:"omitempty,url"` // 字體檔案 URL，選填且需為有效的 URL 格式
}

type FontsResponse struct {
	ID          string `json:"id"`          // 字體 ID
	Name        string `json:"name"`        // 字體名稱
	Description string `json:"description"` // 字體描述
	URL         string `json:"url"`         // 字體檔案 URL
	UpdatedAt   string `json:"updated_at"`  // 最後更新時間，ISO 8601 格式
	CreatedAt   string `json:"created_at"`  // 建立時間，ISO 8601 格式
}

type FontsListResponse struct {
	Total int             `json:"total"` // 總筆數
	Items []FontsResponse `json:"items"` // 字體列表
}

type FontInfo struct {
	Filename  string `json:"filename"`
	SizeBytes int64  `json:"size_bytes"` // ← 新增，前端顯示檔案大小用
	UpdatedAt string `json:"updated_at"` // ← 新增，os.FileInfo.ModTime()
}
