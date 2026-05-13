package repository

import (
	"time"

	"esl_backend/internal/models"
)

// ─── Pagination ───────────────────────────────────────────────────────────────

// PageQuery 分頁查詢參數
type PageQuery struct {
	Page     int    // 頁碼，從 1 開始
	PageSize int    // 每頁筆數，預設 20，上限 100
	Search   string // 模糊搜尋關鍵字（可選）
}

// Offset 計算 SQL OFFSET
func (q PageQuery) Offset() int {
	if q.Page < 1 {
		q.Page = 1
	}
	return (q.Page - 1) * q.Limit()
}

// Limit 套用上限保護
func (q PageQuery) Limit() int {
	if q.PageSize <= 0 {
		return 20
	}
	if q.PageSize > 100 {
		return 100
	}
	return q.PageSize
}

// PageResult 分頁回傳結果
type PageResult[T any] struct {
	Items    []T   // 本頁資料
	Total    int64 // 總筆數（用於前端計算總頁數）
	Page     int   // 目前頁碼
	PageSize int   // 本頁筆數上限
}

// ─── MySQL-backed Repositories ────────────────────────────────────────────────

type GatewayRepository interface {
	GetAll() ([]models.Gateway, error)
	GetByID(id string) (*models.Gateway, error)
	Create(gateway *models.Gateway) error
	Update(gateway *models.Gateway) error
	Delete(id string) error
	// 由 WSManager 呼叫，更新在線狀態與最後上線時間
	UpdateStatus(id string, status string, lastSeenAt *time.Time) error
}

type TagRepository interface {
	// List 支援分頁與關鍵字搜尋（mac_address 模糊比對）
	List(q PageQuery) (PageResult[models.Tag], error)
	GetByMAC(mac string) (*models.Tag, error)
	Create(tag *models.Tag) error
	Update(tag *models.Tag) error
	Delete(mac string) error
	GetByGatewayID(gatewayID string) ([]models.Tag, error)
	// 商品價格變動時，查出所有需更新的標籤（內部批次用，不分頁）
	GetByProductID(productID string) ([]models.Tag, error)
	GetPendingTags() ([]models.Tag, error)
	UpdateSyncStatus(mac string, status string) error
}

type ProductRepository interface {
	// List 支援分頁與關鍵字搜尋（name / barcode 模糊比對）
	List(q PageQuery) (PageResult[models.Product], error)
	GetByID(id int) (*models.Product, error)
	Create(product *models.Product) error
	Update(product *models.Product) error
	Delete(id int) error
}

type DiscountPatternRepository interface {
	// List 支援分頁與關鍵字搜尋（name 模糊比對）
	List(q PageQuery) (PageResult[models.DiscountPattern], error)
	GetByID(id string) (*models.DiscountPattern, error)
	Create(pattern *models.DiscountPattern) error
	Update(pattern *models.DiscountPattern) error
	Delete(id string) error
}

// ─── File-system-backed Repositories ─────────────────────────────────────────

// LayoutFileRepository 操作 data/layouts/*.layout.json
type LayoutFileRepository interface {
	GetAll() ([]models.Layout, error)
	GetByID(id string) (*models.Layout, error)
	Save(layout *models.Layout) error
	Delete(id string) error
}

// FontFileRepository 操作 data/fonts/
type FontFileRepository interface {
	List() ([]string, error)
	// GetPath 回傳字體檔案的完整路徑，供 freetype 直接載入
	GetPath(name string) (string, error)
	GetBytes(name string) ([]byte, error)
	Save(name string, data []byte) error
	Delete(name string) error
}

// ESLModelFileRepository 操作 data/esl_models/*.model.json
type ESLModelFileRepository interface {
	GetAll() ([]models.ESLModel, error)
	GetByID(id string) (*models.ESLModel, error)
	Save(model *models.ESLModel) error
	Delete(id string) error
}
