package dto

// ErrorResponse 用於錯誤回應，包含錯誤碼和錯誤訊息
type ErrorResponse struct {
	Code    int    `json:"code"`    // 錯誤碼，例如 400、404、500 等
	Message string `json:"message"` // 錯誤訊息說明，例如 "參數錯誤"、"資源未找到"、"伺服器錯誤" 等
}

type SuccessResponse struct {
	Code    int         `json:"code"`           // 成功碼，例如 200
	Message string      `json:"message"`        // 成功訊息說明，例如 "成功"
	Data    interface{} `json:"data,omitempty"` // 可選的資料欄位，根據不同 API 可能包含不同內容
}

// 建議將 PagedResponse 的 Items 欄位 json tag 與 APIResponse 對齊
type PagedResponse[T any] struct {
	Items      []T   `json:"items"`       // 統一用 items，前端好處理
	Total      int64 `json:"total"`       // 總筆數
	Page       int   `json:"page"`        // 當前頁碼
	PageSize   int   `json:"page_size"`   // 每頁筆數
	TotalPages int   `json:"total_pages"` // 總頁數
}

// 工廠函式，自動計算 TotalPages
func NewPagedResponse[T any](items []T, total int64, page, pageSize int) PagedResponse[T] {
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}
	return PagedResponse[T]{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
}
