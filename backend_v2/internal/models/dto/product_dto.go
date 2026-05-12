package dto

type CreateProductRequest struct {
	Name              string  `json:"name" binding:"required"`                                  // 產品名稱，必填
	Description       string  `json:"description"`                                              // 產品描述，選填
	Price             float64 `json:"price" binding:"required,gt=0"`                            // 產品價格，必填且需大於 0
	OriginalPrice     float64 `json:"original_price" binding:"gte=0"`                           // 原價，選填且需大於或等於 0
	DiscountPatternID string  `json:"discount_pattern_id"`                                      // 適用的折扣模式 ID，可以是單一 ID 或多個 ID 的 JSON 陣列，選填
	Barcode           string  `json:"barcode"`                                                  // 條碼，選填
	StockStatus       string  `json:"stock_status" binding:"oneof=sufficient low out_of_stock"` // 庫存狀態，選填且需為 "sufficient"、"low" 或 "out_of_stock"
	ExtraData         string  `json:"extra_data"`                                               // 其他額外資訊的 JSON 字串，選填
}

type UpdateProductRequest struct {
	Name              *string  `json:"name"`
	Description       *string  `json:"description"`
	Price             *float64 `json:"price"             binding:"omitempty,gt=0"`
	OriginalPrice     *float64 `json:"original_price"    binding:"omitempty,gt=0"`
	DiscountPatternID *string  `json:"discount_pattern_id"`
	Barcode           *string  `json:"barcode"`
	StockStatus       *string  `json:"stock_status"`
	ExtraData         *string  `json:"extra_data"`
}

type ProductResponse struct {
	ID                int     `json:"id"`                  // 產品 ID
	Name              string  `json:"name"`                // 產品名稱
	Description       string  `json:"description"`         // 產品描述
	Price             float64 `json:"price"`               // 產品價格
	OriginalPrice     float64 `json:"original_price"`      // 原價
	DiscountPatternID string  `json:"discount_pattern_id"` // 適用的折扣模式 ID，可以是單一 ID 或多個 ID 的 JSON 陣列
	Barcode           string  `json:"barcode"`             // 條碼
	StockStatus       string  `json:"stock_status"`        // 庫存狀態
	ExtraData         string  `json:"extra_data"`          // 其他額外資訊的 JSON 字串
	UpdatedAt         string  `json:"updated_at"`          // 最後更新時間，ISO 8601 格式
	CreatedAt         string  `json:"created_at"`          // 建立時間，ISO 8601 格式
}

type ProductListResponse struct {
	Total int               `json:"total"` // 總筆數
	Items []ProductResponse `json:"items"` // 產品列表
}
