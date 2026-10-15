# Backend V2 架構規劃與開發文件

> **文件版本**: v1.0  
> **建立日期**: 2026-05-07  
> **專案名稱**: TAS-ESL Backend V2  
> **基於**: `backend/` (V1) 完整功能分析  

---

## 目錄

1. [專案背景與目標](#1-專案背景與目標)
2. [Backend V1 功能清單（現況分析）](#2-backend-v1-功能清單現況分析)
3. [Backend V2 架構設計](#3-backend-v2-架構設計)
4. [目錄結構規劃](#4-目錄結構規劃)
5. [資料模型設計（Models）](#5-資料模型設計models)
6. [API 路由規劃](#6-api-路由規劃)
7. [各層級詳細設計](#7-各層級詳細設計)
8. [V1 → V2 變更差異對照表](#8-v1--v2-變更差異對照表)
9. [TODO List（開發任務清單）](#9-todo-list開發任務清單)
10. [開發優先順序與里程碑](#10-開發優先順序與里程碑)
11. [技術債與改進項目](#11-技術債與改進項目)
12. [部署與配置](#12-部署與配置)

---

## 1. 專案背景與目標

### 1.1 專案簡介

TAS-ESL 是一套電子貨架標籤 (Electronic Shelf Label) 管理系統，採混合邊緣架構：
- **Frontend**: React SPA + Nginx
- **Backend**: Go API Server (Gin + GORM + MySQL)
- **Gateway Driver**: Go 程式，透過 USB 虛擬串口與藍牙閘道器通訊
- **通訊協定**: 自定義二進位幀格式 (0xAA 0x55 Header + MAC + CMD + Payload + CRC16)

### 1.2 V2 重構目標

| 目標 | 說明 |
|------|------|
| **架構改進** | 從 V1 的全域函式/包級變數改為依賴注入 (DI)，提高可測試性與解耦度 |
| **Layout 引擎重寫** | V1 使用硬編碼的 `image_generator.go` 產生固定版面，V2 改為 JSON Layout 配置驅動的通用渲染引擎 |
| **ESL 型號管理** | V1 硬編碼螢幕尺寸對照表，V2 引入 ESL Model 概念，支援動態管理不同型號的面板參數 |
| **折扣模式增強** | V1 的 `DiscountPattern` 僅有基本結構，V2 增加 `pattern_args`（折扣參數 JSON）和 `discount_timeframe`（時間區間） |
| **檔案型 Repository** | 新增 Layout/Font 的檔案系統 Repository，支援 JSON 配置檔管理 |
| **資料目錄外置** | 使用 Docker Volume 掛載 `/data/` 目錄（logs、fonts、layouts、firmware、esl_models） |
| **API 文件化** | 新增 Swagger/OpenAPI 文件自動生成 |

---

## 2. Backend V1 功能清單（現況分析）

### 2.1 已實作功能模組

```
┌─────────────────────────────────────────────────────────┐
│                    Backend V1 功能總覽                     │
├─────────────┬───────────────────────────────────────────┤
│   模組       │ 功能                                      │
├─────────────┼───────────────────────────────────────────┤
│ Gateway     │ CRUD + WebSocket 連線管理 + SSE 狀態推播     │
│ Tag         │ CRUD + RefreshTag (推送畫面更新)             │
│ Product     │ CRUD + 價格變動自動觸發標籤更新               │
│ Template    │ CRUD (含 LayoutConfig JSON 欄位)            │
│ Font        │ 上傳/列表/下載/預覽/刪除                     │
│ Image Gen   │ 硬編碼版面產生器 (商品名稱/價格/條碼)          │
│ WS Manager  │ Gateway WebSocket 連線池 + 二進位協定解析      │
│ Health      │ 健康檢查端點                                │
│ Config/DB   │ GORM MySQL 連線 + AutoMigrate               │
│ CORS        │ 全域 CORS 中介層                             │
└─────────────┴───────────────────────────────────────────┘
```

### 2.2 V1 架構問題分析

| 問題 | 說明 | V2 解法 |
|------|------|---------|
| 全域變數耦合 | `config.DB` 全域變數、`service` 包直接呼叫 `mysql` 包函式 | 介面抽象 + 依賴注入 |
| Handler 直呼 Service 全域函式 | Handler 直接呼叫 `service.GetAllGateways()` 等包級函式 | Handler 持有 Service 介面 |
| 無 Repository 介面 | Repository 為具體實作，無法替換或 Mock | 定義 Repository Interface |
| 硬編碼圖片生成 | `image_generator.go` 固定版面 | Layout JSON 驅動渲染引擎 |
| 螢幕尺寸硬編碼 | `getScreenResolution()` switch-case | ESL Model 資料表/檔案管理 |
| Template 結構單薄 | `LayoutConfig` 為純文字欄位 | V2 的 Layout 使用結構化 JSON + 型別解析 |
| 無日誌管理 | 使用 `log.Printf` | 結構化日誌 (slog 或 zerolog) |
| 無 API 文件 | 手動維護 | Swagger 自動生成 |
| 無單元測試 | 全域依賴難以測試 | 介面 Mock + Table-Driven Tests |
| 字體路徑硬編碼 | `./fonts` 固定路徑 | `data/fonts/` 可配置路徑 |

---

## 3. Backend V2 架構設計

### 3.1 系統架構圖

```
┌─────────────────────────────────────────────────────────────────┐
│                        Frontend (React SPA)                     │
│                         http://localhost                        │
└──────────────────────────────┬──────────────────────────────────┘
                               │ HTTP REST API / SSE
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Backend V2 (Go + Gin)                       │
│                      http://localhost:8087                       │
│                                                                 │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │                     Router Layer                         │    │
│  │  • Gin Engine + CORS Middleware + Auth Middleware         │    │
│  │  • /api/v2/...                                          │    │
│  └───────────────────────┬─────────────────────────────────┘    │
│                          │                                      │
│  ┌───────────────────────▼─────────────────────────────────┐    │
│  │                    Handler Layer                         │    │
│  │  • GatewayHandler      (REST + SSE)                     │    │
│  │  • TagHandler          (REST + Refresh)                  │    │
│  │  • ProductHandler      (REST)                            │    │
│  │  • LayoutHandler       (REST + Preview)                  │    │
│  │  • FontHandler         (File Upload/Download)            │    │
│  │  • ESLModelHandler     (REST)                            │    │
│  │  • DiscountHandler     (REST)                            │    │
│  │  • HealthHandler       (Health Check)                    │    │
│  │  • WebSocketHandler    (Gateway WS)                      │    │
│  └───────────────────────┬─────────────────────────────────┘    │
│                          │ 依賴注入 (Interface)                  │
│  ┌───────────────────────▼─────────────────────────────────┐    │
│  │                    Service Layer                         │    │
│  │  • GatewayService      (業務邏輯 + 狀態管理)              │    │
│  │  • TagService          (標籤管理 + RefreshTag)            │    │
│  │  • ProductService      (商品管理 + 連動更新)              │    │
│  │  • LayoutService       (Layout 管理 + 渲染引擎)           │    │
│  │  • FontService         (字體檔案管理)                     │    │
│  │  • ESLModelService     (ESL 型號管理)                     │    │
│  │  • DiscountService     (折扣模式管理)                     │    │
│  │  • ImageRenderService  (Layout→Image 渲染管線)            │    │
│  │  • WSManager           (WebSocket 連線池管理)             │    │
│  └──────────┬─────────────────────────────┬────────────────┘    │
│             │                             │                     │
│  ┌──────────▼──────────┐   ┌──────────────▼────────────────┐    │
│  │  Repository Layer   │   │   File Repository Layer       │    │
│  │  (MySQL / GORM)     │   │   (File System)               │    │
│  │                     │   │                               │    │
│  │  • GatewayRepo      │   │  • LayoutFileRepo             │    │
│  │  • TagRepo          │   │  • FontFileRepo               │    │
│  │  • ProductRepo      │   │  • ESLModelFileRepo           │    │
│  │  • DiscountRepo     │   │  • FirmwareFileRepo           │    │
│  └──────────┬──────────┘   └──────────────┬────────────────┘    │
│             │                             │                     │
│  ┌──────────▼──────────┐   ┌──────────────▼────────────────┐    │
│  │      MySQL 8.0      │   │     /data/ (Docker Volume)    │    │
│  │    (esl_db_v2)      │   │  ├── fonts/                   │    │
│  │                     │   │  ├── layouts/                  │    │
│  │  gateways           │   │  ├── esl_models/              │    │
│  │  tags               │   │  ├── firmware/                 │    │
│  │  products           │   │  └── logs/                     │    │
│  │  discount_patterns  │   │                               │    │
│  └─────────────────────┘   └───────────────────────────────┘    │
│                                                                 │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │              Layout Render Engine                         │   │
│  │  ┌──────────┐ ┌───────────┐ ┌────────────┐              │   │
│  │  │ drawText │ │ drawImage │ │ drawBarcode│              │   │
│  │  └──────────┘ └───────────┘ └────────────┘              │   │
│  │  ┌──────────┐ ┌───────────┐ ┌────────────┐              │   │
│  │  │ drawRect │ │ drawLine  │ │ drawQRCode │              │   │
│  │  └──────────┘ └───────────┘ └────────────┘              │   │
│  │                                                          │   │
│  │  Layout JSON → Canvas → ESL Binary Format (1-bit/2-bit) │   │
│  └──────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
                               │
                    WebSocket (Binary)
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                  Gateway Driver (Host Process)                  │
│           ws://backend:8087/api/v2/ws/gateways/:id              │
│                          ↕ USB Serial                           │
│                  Bluetooth EPD Gateway Hardware                  │
│                          ↕ BLE                                  │
│                   ESL E-Paper Display Tags                       │
└─────────────────────────────────────────────────────────────────┘
```

### 3.2 分層架構說明

```
┌───────────────┐
│   Handler     │  ← HTTP 請求處理、參數驗證、回應序列化
├───────────────┤
│   Service     │  ← 業務邏輯、跨 Repository 協調、事件觸發
├───────────────┤
│  Repository   │  ← 資料存取抽象 (MySQL / File System)
├───────────────┤
│   Models      │  ← 資料結構定義 (DB Entity / DTO / Domain)
└───────────────┘
```

### 3.3 依賴注入流程

```
main.go
  │
  ├─ config.LoadConfig()                    // 讀取環境變數/配置檔
  ├─ config.ConnectDB()                     // 建立 MySQL 連線
  │
  ├─ Repository 初始化
  │   ├─ gatewayRepo  = mysql.NewGatewayRepo(db)
  │   ├─ tagRepo      = mysql.NewTagRepo(db)
  │   ├─ productRepo  = mysql.NewProductRepo(db)
  │   ├─ discountRepo = mysql.NewDiscountRepo(db)
  │   ├─ layoutRepo   = file.NewLayoutFileRepo(cfg.DataDir)
  │   ├─ fontRepo     = file.NewFontFileRepo(cfg.DataDir)
  │   └─ eslModelRepo = file.NewESLModelFileRepo(cfg.DataDir)
  │
  ├─ Service 初始化 (注入 Repository)
  │   ├─ gatewayService  = service.NewGatewayService(gatewayRepo)
  │   ├─ wsManager       = service.NewWSManager(gatewayService)
  │   ├─ layoutService   = service.NewLayoutService(layoutRepo, fontRepo)
  │   ├─ renderService   = service.NewImageRenderService(layoutService, fontRepo)
  │   ├─ eslModelService = service.NewESLModelService(eslModelRepo)
  │   ├─ productService  = service.NewProductService(productRepo, tagRepo, renderService, wsManager)
  │   ├─ tagService      = service.NewTagService(tagRepo, productRepo, renderService, wsManager, eslModelService)
  │   ├─ discountService = service.NewDiscountService(discountRepo)
  │   └─ fontService     = service.NewFontService(fontRepo)
  │
  ├─ Handler 初始化 (注入 Service)
  │   ├─ gatewayHandler  = handler.NewGatewayHandler(gatewayService)
  │   ├─ tagHandler      = handler.NewTagHandler(tagService)
  │   ├─ productHandler  = handler.NewProductHandler(productService)
  │   ├─ layoutHandler   = handler.NewLayoutHandler(layoutService)
  │   ├─ fontHandler     = handler.NewFontHandler(fontService)
  │   ├─ eslModelHandler = handler.NewESLModelHandler(eslModelService)
  │   ├─ discountHandler = handler.NewDiscountHandler(discountService)
  │   └─ wsHandler       = handler.NewWSHandler(wsManager)
  │
  ├─ router.SetupRouter(handlers...)        // 註冊路由
  └─ r.Run(":8087")                         // 啟動伺服器
```

---

## 4. 目錄結構規劃

```
backend_v2/
├── cmd/
│   └── api/
│       └── main.go                     # 應用程式進入點 (DI wiring)
│
├── internal/
│   ├── config/
│   │   ├── config.go                   # 應用程式配置 (env / yaml)
│   │   └── db.go                       # MySQL 連線建立
│   │
│   ├── models/
│   │   ├── gateway.go                  # Gateway 資料模型
│   │   ├── tag.go                      # Tag 資料模型
│   │   ├── product.go                  # Product 資料模型
│   │   ├── discount_pattern.go         # DiscountPattern 資料模型
│   │   ├── layout.go                   # Layout 結構 (含 LayoutElement 介面)
│   │   ├── esl_model.go               # ESL 型號資料模型
│   │   ├── dto/
│   │   │   ├── gateway_dto.go          # Gateway 請求/回應 DTO
│   │   │   ├── tag_dto.go             # Tag 請求/回應 DTO
│   │   │   ├── product_dto.go         # Product 請求/回應 DTO
│   │   │   ├── layout_dto.go          # Layout 請求/回應 DTO
│   │   │   └── common_dto.go          # 通用回應結構 (ErrorResponse, PagedResponse 等)
│   │   └── enums/
│   │       ├── sync_status.go          # SyncStatus 枚舉
│   │       ├── gateway_status.go       # GatewayStatus 枚舉
│   │       └── color_mode.go           # ColorMode 枚舉
│   │
│   ├── repository/
│   │   ├── interfaces.go              # 所有 Repository Interface 定義
│   │   ├── mysql/
│   │   │   ├── gateway_repo.go         # Gateway MySQL Repository
│   │   │   ├── tag_repo.go            # Tag MySQL Repository
│   │   │   ├── product_repo.go        # Product MySQL Repository
│   │   │   └── discount_repo.go       # DiscountPattern MySQL Repository
│   │   └── file/
│   │       ├── layout_repo.go          # Layout 檔案 Repository
│   │       ├── font_repo.go           # Font 檔案 Repository
│   │       ├── esl_model_repo.go      # ESL Model 檔案 Repository
│   │       └── firmware_repo.go       # Firmware 檔案 Repository
│   │
│   ├── service/
│   │   ├── gateway_service.go          # Gateway 業務邏輯
│   │   ├── tag_service.go             # Tag 業務邏輯 + RefreshTag
│   │   ├── product_service.go         # Product 業務邏輯 + 連動更新
│   │   ├── layout_service.go          # Layout 管理 + CRUD
│   │   ├── font_service.go           # Font 管理
│   │   ├── esl_model_service.go       # ESL 型號管理
│   │   ├── discount_service.go        # 折扣模式管理
│   │   ├── ws_manager.go             # WebSocket 連線池 + 二進位協定
│   │   └── render/
│   │       ├── engine.go              # 渲染引擎主入口
│   │       ├── canvas.go             # Canvas 操作封裝
│   │       ├── draw_text.go          # 文字元素繪製
│   │       ├── draw_image.go         # 圖片元素繪製
│   │       ├── draw_barcode.go       # 條碼元素繪製
│   │       ├── draw_qrcode.go        # QR Code 元素繪製
│   │       ├── draw_rect.go          # 矩形/背景繪製
│   │       ├── draw_line.go          # 線條繪製
│   │       ├── color_convert.go      # 顏色轉換工具
│   │       ├── esl_encoder.go        # ESL 二進位格式編碼 (1-bit BW / 2-bit BWR)
│   │       └── helpers.go            # 渲染輔助函式
│   │
│   ├── handler/
│   │   ├── gateway_handler.go          # Gateway REST + SSE Handler
│   │   ├── tag_handler.go            # Tag REST Handler
│   │   ├── product_handler.go        # Product REST Handler
│   │   ├── layout_handler.go         # Layout REST + Preview Handler
│   │   ├── font_handler.go           # Font File Handler
│   │   ├── esl_model_handler.go      # ESL Model Handler
│   │   ├── discount_handler.go       # DiscountPattern Handler
│   │   ├── ws_handler.go             # WebSocket Handler
│   │   ├── health_handler.go         # Health Check Handler
│   │   └── middleware/
│   │       ├── cors.go               # CORS 中介層
│   │       ├── logger.go             # 請求日誌中介層
│   │       ├── error_handler.go      # 全域錯誤處理中介層
│   │       └── auth.go               # 認證中介層 (預留)
│   │
│   └── router/
│       └── router.go                  # 路由設定 + 中介層掛載
│
├── data/                               # Docker Volume 掛載點
│   ├── fonts/                          # 字體檔案 (.ttf, .otf)
│   ├── layouts/                        # Layout JSON 配置檔 (*.layout.json)
│   ├── esl_models/                     # ESL 型號定義檔 (*.model.json)
│   ├── firmware/                       # 韌體檔案
│   └── logs/                           # 應用程式日誌
│
├── migrations/
│   ├── 000001_create_gateways_table.up.sql
│   ├── 000001_create_gateways_table.down.sql
│   ├── 000002_create_tags_table.up.sql
│   ├── 000002_create_tags_table.down.sql
│   ├── 000003_create_products_table.up.sql
│   ├── 000003_create_products_table.down.sql
│   ├── 000004_create_discount_patterns_table.up.sql
│   └── 000004_create_discount_patterns_table.down.sql
│
├── docs/
│   └── swagger.json                    # API 文件 (自動生成)
│
├── Dockerfile
├── go.mod
└── go.sum
```

---

## 5. 資料模型設計（Models）

### 5.1 Gateway

```go
// internal/models/gateway.go
type Gateway struct {
    ID         string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
    IPAddress  string     `gorm:"type:varchar(45);not null;unique" json:"ip_address"`
    Name       string     `gorm:"type:varchar(255);not null" json:"name"`
    Status     string     `gorm:"type:varchar(50);not null;default:'offline'" json:"status"`
    LastSeenAt *time.Time `gorm:"type:timestamp" json:"last_seen_at"`
    CreatedAt  time.Time  `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at"`
}
```

> **V2 變更**: 結構不變，但移除全域 `config.DB` 依賴，改為透過 Repository 介面存取。

### 5.2 Tag

```go
// internal/models/tag.go
type Tag struct {
    MacAddress      string     `gorm:"primaryKey;type:varchar(50)" json:"mac_address"`
    GatewayID       string     `gorm:"type:varchar(36);not null" json:"gateway_id"`
    ProductID       *string    `gorm:"type:varchar(255)" json:"product_id"`
    TemplateID      string     `gorm:"type:varchar(36);not null" json:"template_id"` // 對應 Layout ID
    ESLModel        string     `gorm:"type:varchar(50);not null" json:"esl_model"`   // ← V2 新增：ESL 型號 ID
    BatteryVoltage  float32    `gorm:"type:float" json:"battery_voltage"`
    RefreshCount    int        `gorm:"type:int;default:0" json:"refresh_count"`
    FirmwareVersion string     `gorm:"type:varchar(50)" json:"firmware_version"`
    CurrentImageURL string     `gorm:"type:text" json:"current_image_url"`
    SyncStatus      string     `gorm:"type:varchar(50);default:'pending'" json:"sync_status"`
    LastRefreshAt   *time.Time `gorm:"type:timestamp" json:"last_refresh_at"`
    LastHeartbeatAt *time.Time `gorm:"type:timestamp" json:"last_heartbeat_at"`
}
```

> **V2 變更**: `ScreenSize` + `ColorType` → `ESLModel`（ESL 型號 ID），螢幕尺寸與色彩模式由 ESL Model 定義檔管理。

### 5.3 Product

```go
// internal/models/product.go
type Product struct {
    ID                int       `gorm:"primaryKey;autoIncrement" json:"id"`    // ← V2 改為 int 自增
    Name              string    `gorm:"type:varchar(255);not null" json:"name"`
    Description       string    `gorm:"type:varchar(255)" json:"description"` // ← V2 新增
    Price             float64   `gorm:"type:decimal(10,2);not null" json:"price"`
    OriginalPrice     float64   `gorm:"type:decimal(10,2)" json:"original_price"` // ← V2 改為非指標
    DiscountPatternID string    `gorm:"type:json" json:"discount_pattern_id"` // ← V2 改為 JSON (支援多折扣)
    Barcode           string    `gorm:"type:varchar(100)" json:"barcode"`
    StockStatus       string    `gorm:"type:varchar(50);default:'sufficient'" json:"stock_status"`
    ExtraData         string    `gorm:"type:json" json:"extra_data"`
    UpdatedAt         time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"updated_at"`
    CreatedAt         time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at"` // ← V2 新增
}
```

### 5.4 DiscountPattern

```go
// internal/models/discount_pattern.go
type DiscountPattern struct {
    ID                string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
    Name              string    `gorm:"type:varchar(100);not null" json:"name"`
    Description       string    `gorm:"type:varchar(255)" json:"description"`
    PatternArgs       string    `gorm:"type:json" json:"pattern_args"`       // ← V2 新增
    DiscountTimeframe string    `gorm:"type:json" json:"discount_timeframe"` // ← V2 新增
    CreatedAt         time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"created_at"`
}
```

> **V2 變更**: 移除 V1 的 `PatternType` 欄位，改為更彈性的 `PatternArgs` JSON 格式。新增 `DiscountTimeframe` 支援時間區間折扣。

### 5.5 Layout（檔案型，非 DB）

```go
// internal/models/layout.go
type Layout struct {
    ID           string          `json:"id"`
    Name         string          `json:"name"`
    Width        int             `json:"width"`
    Height       int             `json:"height"`
    PanelModel   string          `json:"panel_model"`
    LayoutConfig []LayoutElement `json:"layout_config"`
}

type LayoutElement interface {
    GetType() string
    GetPosition() (x int, y int)
    GetSize() (width int, height int)
}

type LayoutBaseElement struct {
    Type            string `json:"type"`
    FunctionID      string `json:"function_id"`      // 資料欄位對映 ID
    PreviewValue    string `json:"preview_value"`     // 前端預覽值
    X               int    `json:"x"`
    Y               int    `json:"y"`
    Width           int    `json:"width"`
    Height          int    `json:"height"`
    Align           string `json:"alignment"`
    BackgroundColor string `json:"background_color"`
}

type LayoutTextElement struct {
    LayoutBaseElement
    Font          string `json:"font"`
    FontSize      int    `json:"font_size"`
    FontColor     string `json:"font_color"`
    Bold          bool   `json:"bold"`
    Italic        bool   `json:"italic"`
    Underline     bool   `json:"underline"`
    DecimalPlaces *int   `json:"decimal_places,omitempty"` // nil=原始字串; 0=整數; 2=兩位小數
}

type LayoutImageElement struct {
    LayoutBaseElement
    Src string `json:"src"` // 圖片來源 (URL / base64 / 檔案名)
}
```

> **V2 全新設計**: 取代 V1 的 `Template` DB 模型。以 `*.layout.json` 檔案存於 `data/layouts/` 目錄。

### 5.6 ESL Model（檔案型，非 DB）

```go
// internal/models/esl_model.go
type ESLModel struct {
    ID        string `json:"id"`         // 型號 ID，例如 "ESL-2.66-BW"
    Name      string `json:"name"`       // 型號名稱
    Width     int    `json:"width"`      // 面板寬度 (px)
    Height    int    `json:"height"`     // 面板高度 (px)
    ColorMode string `json:"color_mode"` // "BW" 或 "BWR"
    PanelSize string `json:"panel_size"` // "2.66" (英吋)
}
```

> **V2 全新設計**: 取代 V1 硬編碼的 `getScreenResolution()` switch-case。以 `*.model.json` 檔案存於 `data/esl_models/` 目錄。

---

## 6. API 路由規劃

### 6.1 API 版本

所有 API 在 `/api/v2/` 路由群組下。

### 6.2 完整路由表

| Method | Path | Handler | 說明 | V1 對應 |
|--------|------|---------|------|---------|
| **Health** |
| GET | `/api/v2/health` | HealthHandler | 健康檢查 | ✅ 同 V1 |
| **Gateways** |
| GET | `/api/v2/gateways` | GatewayHandler.List | 列出所有 Gateway | ✅ 同 V1 |
| GET | `/api/v2/gateways/events` | GatewayHandler.SSE | SSE 狀態推播 | ✅ 同 V1 |
| GET | `/api/v2/gateways/:id` | GatewayHandler.Get | 取得單一 Gateway | ✅ 同 V1 |
| POST | `/api/v2/gateways` | GatewayHandler.Create | 新增 Gateway | ✅ 同 V1 |
| PUT | `/api/v2/gateways/:id` | GatewayHandler.Update | 更新 Gateway | ✅ 同 V1 |
| DELETE | `/api/v2/gateways/:id` | GatewayHandler.Delete | 刪除 Gateway | ✅ 同 V1 |
| **WebSocket** |
| GET | `/api/v2/ws/gateways/:id` | WSHandler.Handle | Gateway WS 連線 | ✅ 同 V1 |
| **Tags** |
| GET | `/api/v2/tags` | TagHandler.List | 列出所有 Tag | ✅ 同 V1 |
| GET | `/api/v2/tags/:mac` | TagHandler.Get | 取得單一 Tag | ✅ 同 V1 |
| POST | `/api/v2/tags` | TagHandler.Create | 新增 Tag | ✅ 同 V1 |
| PUT | `/api/v2/tags/:mac` | TagHandler.Update | 更新 Tag | ✅ 同 V1 |
| DELETE | `/api/v2/tags/:mac` | TagHandler.Delete | 刪除 Tag | ✅ 同 V1 |
| POST | `/api/v2/tags/:mac/refresh` | TagHandler.Refresh | 手動刷新 Tag 畫面 | ✅ 同 V1 |
| **Products** |
| GET | `/api/v2/products` | ProductHandler.List | 列出所有 Product | ✅ 同 V1 |
| GET | `/api/v2/products/:id` | ProductHandler.Get | 取得單一 Product | ✅ 同 V1 |
| POST | `/api/v2/products` | ProductHandler.Create | 新增 Product | ✅ 同 V1 |
| PUT | `/api/v2/products/:id` | ProductHandler.Update | 更新 Product | ✅ 同 V1 |
| DELETE | `/api/v2/products/:id` | ProductHandler.Delete | 刪除 Product | ✅ 同 V1 |
| **Layouts** *(V2 新增，取代 V1 Templates)* |
| GET | `/api/v2/layouts` | LayoutHandler.List | 列出所有 Layout | 🆕 取代 Templates |
| GET | `/api/v2/layouts/:id` | LayoutHandler.Get | 取得單一 Layout | 🆕 |
| POST | `/api/v2/layouts` | LayoutHandler.Create | 新增 Layout | 🆕 |
| PUT | `/api/v2/layouts/:id` | LayoutHandler.Update | 更新 Layout | 🆕 |
| DELETE | `/api/v2/layouts/:id` | LayoutHandler.Delete | 刪除 Layout | 🆕 |
| POST | `/api/v2/layouts/:id/preview` | LayoutHandler.Preview | 預覽 Layout 渲染結果 | 🆕 |
| **Fonts** |
| GET | `/api/v2/fonts` | FontHandler.List | 列出所有字體 | ✅ 同 V1 |
| POST | `/api/v2/fonts/upload` | FontHandler.Upload | 上傳字體檔案 | ✅ 同 V1 |
| GET | `/api/v2/fonts/:filename` | FontHandler.Download | 下載字體檔案 | ✅ 同 V1 |
| GET | `/api/v2/fonts/:filename/preview` | FontHandler.Preview | 預覽字體資訊 | ✅ 同 V1 |
| DELETE | `/api/v2/fonts/:filename` | FontHandler.Delete | 刪除字體檔案 | ✅ 同 V1 |
| **ESL Models** *(V2 新增)* |
| GET | `/api/v2/esl-models` | ESLModelHandler.List | 列出所有 ESL 型號 | 🆕 |
| GET | `/api/v2/esl-models/:id` | ESLModelHandler.Get | 取得單一 ESL 型號 | 🆕 |
| POST | `/api/v2/esl-models` | ESLModelHandler.Create | 新增 ESL 型號 | 🆕 |
| PUT | `/api/v2/esl-models/:id` | ESLModelHandler.Update | 更新 ESL 型號 | 🆕 |
| DELETE | `/api/v2/esl-models/:id` | ESLModelHandler.Delete | 刪除 ESL 型號 | 🆕 |
| **Discount Patterns** *(V2 新增)* |
| GET | `/api/v2/discounts` | DiscountHandler.List | 列出所有折扣模式 | 🆕 |
| GET | `/api/v2/discounts/:id` | DiscountHandler.Get | 取得單一折扣模式 | 🆕 |
| POST | `/api/v2/discounts` | DiscountHandler.Create | 新增折扣模式 | 🆕 |
| PUT | `/api/v2/discounts/:id` | DiscountHandler.Update | 更新折扣模式 | 🆕 |
| DELETE | `/api/v2/discounts/:id` | DiscountHandler.Delete | 刪除折扣模式 | 🆕 |

---

## 7. 各層級詳細設計

### 7.1 Repository Interface 定義

```go
// internal/repository/interfaces.go
package repository

type GatewayRepository interface {
    GetAll() ([]models.Gateway, error)
    GetByID(id string) (*models.Gateway, error)
    Create(gateway *models.Gateway) error
    Update(gateway *models.Gateway) error
    Delete(id string) error
    UpdateStatus(id string, status string, lastSeenAt *time.Time) error
}

type TagRepository interface {
    GetAll() ([]models.Tag, error)
    GetByMAC(mac string) (*models.Tag, error)
    Create(tag *models.Tag) error
    Update(tag *models.Tag) error
    Delete(mac string) error
    GetByGatewayID(gatewayID string) ([]models.Tag, error)
    GetByProductID(productID string) ([]models.Tag, error)
}

type ProductRepository interface {
    GetAll() ([]models.Product, error)
    GetByID(id int) (*models.Product, error)
    Create(product *models.Product) error
    Update(product *models.Product) error
    Delete(id int) error
}

type DiscountPatternRepository interface {
    GetAll() ([]models.DiscountPattern, error)
    GetByID(id string) (*models.DiscountPattern, error)
    Create(pattern *models.DiscountPattern) error
    Update(pattern *models.DiscountPattern) error
    Delete(id string) error
}

type LayoutFileRepository interface {
    GetAll() ([]models.Layout, error)
    GetByID(id string) (*models.Layout, error)
    Save(layout *models.Layout) error
    Delete(id string) error
}

type FontFileRepository interface {
    List() ([]string, error)
    GetPath(name string) (string, error)
    GetBytes(name string) ([]byte, error)
    Save(name string, data []byte) error
    Delete(name string) error
}

type ESLModelFileRepository interface {
    GetAll() ([]models.ESLModel, error)
    GetByID(id string) (*models.ESLModel, error)
    Save(model *models.ESLModel) error
    Delete(id string) error
}
```

### 7.2 Service 層設計原則

每個 Service：
1. **持有 Repository 介面** — 方便替換實作（MySQL、File、Mock）
2. **封裝業務邏輯** — 如價格變動觸發標籤刷新、Layout 渲染等
3. **不直接接觸 HTTP** — 只處理 Domain 物件，不碰 `*gin.Context`
4. **可注入其他 Service** — 例如 `TagService` 需要 `RenderService` 和 `WSManager`

### 7.3 Layout 渲染引擎設計

```
渲染流程：
┌─────────────┐   ┌──────────────┐   ┌───────────────┐   ┌──────────────┐
│ Layout JSON │ → │ Parse Layout │ → │ Render Canvas │ → │ ESL Encode   │
│ (*.layout.  │   │ Elements     │   │ (RGBA Image)  │   │ (1-bit/2-bit │
│   json)     │   │              │   │               │   │  binary)     │
└─────────────┘   └──────────────┘   └───────────────┘   └──────────────┘
                                            │
                         ┌──────────────────┼──────────────────┐
                         ▼                  ▼                  ▼
                   ┌───────────┐    ┌─────────────┐    ┌──────────────┐
                   │ drawText  │    │ drawImage   │    │ drawBarcode  │
                   │           │    │             │    │ drawQRCode   │
                   └───────────┘    └─────────────┘    └──────────────┘
```

**渲染引擎核心邏輯**：

```go
// internal/service/render/engine.go
type RenderEngine struct {
    fontRepo repository.FontFileRepository
}

func (e *RenderEngine) RenderLayout(layout *models.Layout, data interface{}) ([]byte, error) {
    // 1. 建立空白 Canvas (RGBA)
    canvas := image.NewRGBA(image.Rect(0, 0, layout.Width, layout.Height))
    // 填白色背景
    draw.Draw(canvas, canvas.Bounds(), image.White, image.ZP, draw.Src)

    // 2. 逐一繪製每個 Layout Element
    for _, element := range layout.LayoutConfig {
        switch elem := element.(type) {
        case models.LayoutTextElement:
            drawTextElement(canvas, elem, data, e.fontRepo)
        case models.LayoutImageElement:
            drawImageElement(canvas, elem, data)
        }
    }

    // 3. 根據 ESL Model 的 ColorMode 編碼為二進位格式
    return encodeToESLFormat(canvas, layout.Width, layout.Height, colorMode)
}
```

### 7.4 WebSocket Manager 設計

```go
// internal/service/ws_manager.go
type WSManager struct {
    connections map[string]*GatewayConnection  // gatewayID → connection
    mu          sync.RWMutex
    sseChans    map[chan GatewayStatusEvent]struct{}
    sseMu       sync.RWMutex
    gatewayRepo repository.GatewayRepository
}

type GatewayConnection struct {
    GatewayID string
    Conn      *websocket.Conn
    mu        sync.Mutex     // 寫入互斥鎖
    AckChan   chan []byte     // ACK 接收通道
    rxBuf     []byte          // 接收緩衝區
    rxMu      sync.Mutex
}
```

> **V2 變更**: `WSManager` 接收 `GatewayRepository` 介面（而非直接使用 `config.DB`），方便測試。

### 7.5 Handler 層設計

```go
// 範例：internal/handler/gateway_handler.go
type GatewayHandler struct {
    service *service.GatewayService
}

func NewGatewayHandler(s *service.GatewayService) *GatewayHandler {
    return &GatewayHandler{service: s}
}

func (h *GatewayHandler) List(c *gin.Context) {
    gateways, err := h.service.GetAll()
    if err != nil {
        c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
        return
    }
    c.JSON(http.StatusOK, gateways)
}
// ... Create, Get, Update, Delete, SSE
```

---

## 8. V1 → V2 變更差異對照表

### 8.1 檔案對照

| V1 檔案 | V2 對應 | 變更說明 |
|---------|---------|---------|
| `cmd/api/main.go` | `cmd/api/main.go` | 加入完整 DI wiring |
| `internal/config/db.go` | `internal/config/config.go` + `db.go` | 分離配置與 DB 連線 |
| `internal/models/gateways.go` | `internal/models/gateway.go` | 結構不變，檔名單數化 |
| `internal/models/tags.go` | `internal/models/tag.go` | `ScreenSize`+`ColorType` → `ESLModel` |
| `internal/models/products.go` | `internal/models/product.go` | ID 改 int、新增 Description/CreatedAt |
| `internal/models/templates.go` | **移除** → `internal/models/layout.go` | 資料庫模型改為檔案型 Layout |
| `internal/repository/mysql/gateway_repo.go` | `internal/repository/mysql/gateway_repo.go` | 改為結構體 + 實作介面 |
| `internal/repository/mysql/tag_repo.go` | `internal/repository/mysql/tag_repo.go` | 同上 |
| `internal/repository/mysql/product_repo.go` | `internal/repository/mysql/product_repo.go` | 同上 |
| `internal/repository/mysql/template_repo.go` | **移除** → `internal/repository/file/layout_repo.go` | DB → File System |
| — | `internal/repository/interfaces.go` | 🆕 所有 Repository 介面定義 |
| — | `internal/repository/file/font_repo.go` | 🆕 (V1 font 操作在 handler 內) |
| — | `internal/repository/file/esl_model_repo.go` | 🆕 |
| `internal/service/gateway_service.go` | `internal/service/gateway_service.go` | 全域函式 → 結構體方法 |
| `internal/service/gateway_ws_manager.go` | `internal/service/ws_manager.go` | 注入 GatewayRepo |
| `internal/service/tag_service.go` | `internal/service/tag_service.go` | 注入依賴、使用 ESL Model |
| `internal/service/product_service.go` | `internal/service/product_service.go` | 注入依賴 |
| `internal/service/template_service.go` | **移除** → `internal/service/layout_service.go` | File-based Layout 管理 |
| `internal/service/image_generator.go` | `internal/service/render/engine.go` + 各 draw_*.go | Layout-driven 渲染引擎 |
| `internal/handler/gateway.go` | `internal/handler/gateway_handler.go` | 注入 Service |
| `internal/handler/gateway_ws.go` | `internal/handler/ws_handler.go` | 注入 WSManager |
| `internal/handler/tag.go` | `internal/handler/tag_handler.go` | 注入 Service |
| `internal/handler/product.go` | `internal/handler/product_handler.go` | 注入 Service |
| `internal/handler/template.go` | **移除** → `internal/handler/layout_handler.go` | 新 Layout Handler |
| `internal/handler/font.go` | `internal/handler/font_handler.go` | 注入 FontService |
| `internal/handler/health.go` | `internal/handler/health_handler.go` | 不變 |
| `internal/router/router.go` | `internal/router/router.go` | 路由改為 /api/v2/、接收 Handler struct |
| — | `internal/handler/middleware/` | 🆕 中介層目錄 |
| — | `internal/models/dto/` | 🆕 請求/回應 DTO |
| — | `internal/models/enums/` | 🆕 枚舉類型 |

### 8.2 依賴套件變更

| V1 套件 | V2 狀態 | 說明 |
|---------|---------|------|
| `github.com/gin-gonic/gin` | ✅ 保留 | HTTP 框架 |
| `gorm.io/gorm` + `gorm.io/driver/mysql` | ✅ 保留 | ORM (需加入 go.mod) |
| `github.com/google/uuid` | ✅ 保留 | UUID 生成 |
| `github.com/gorilla/websocket` | ✅ 保留 | WebSocket |
| `github.com/golang/freetype` | ✅ 已有 | 字體渲染 |
| `golang.org/x/image` | ✅ 已有 | 圖像處理 |
| `github.com/boombuler/barcode` | 🆕 需加入 | 條碼生成 |
| `github.com/skip2/go-qrcode` | 🆕 需加入 | QR Code 生成 |
| `github.com/tdewolff/canvas` | ⚠️ 已在 go.mod 但未使用 | 可評估是否取代 freetype |
| `github.com/swaggo/gin-swagger` | 🆕 需加入 | Swagger API 文件 |

---

## 9. TODO List（開發任務清單）

### 📋 Phase 1: 基礎架構建立

- [✅] **T1.1** — 建立 `internal/config/config.go`：配置管理（環境變數讀取、Data 目錄路徑配置）
- [✅] **T1.2** — 建立 `internal/config/db.go`：MySQL 連線初始化（移植 V1，移除 AutoMigrate 全域副作用）
- [✅] **T1.3** — 建立 `internal/repository/interfaces.go`：定義所有 Repository 介面
- [✅] **T1.4** — 建立 `internal/models/dto/common_dto.go`：通用回應結構（ErrorResponse、SuccessResponse、PagedResponse）
- [✅] **T1.5** — 建立 `internal/models/enums/`：枚舉定義（SyncStatus、GatewayStatus、ColorMode）
- [✅] **T1.6** — 更新 `go.mod`：加入 gin、gorm、websocket、uuid 等必要依賴
- [✅] **T1.7** — 建立 `internal/handler/middleware/cors.go`：CORS 中介層
- [✅] **T1.8** — 建立 `internal/handler/middleware/logger.go`：請求日誌中介層
- [✅] **T1.9** — 建立 `internal/handler/middleware/error_handler.go`：全域錯誤處理

### 📋 Phase 2: Gateway 模組（含 WebSocket）

- [✅] **T2.1** — 建立 `internal/models/gateway.go`：Gateway Model（從 V1 移植）
- [✅] **T2.2** — 建立 `internal/models/dto/gateway_dto.go`：CreateGatewayReq、UpdateGatewayReq
- [✅] **T2.3** — 建立 `internal/repository/mysql/gateway_repo.go`：GatewayRepository 實作
- [✅] **T2.4** — 建立 `internal/service/gateway_service.go`：GatewayService（DI 版）
- [✅] **T2.5** — 建立 `internal/service/ws_manager.go`：WSManager（從 V1 gateway_ws_manager.go 重構）
- [✅] **T2.6** — 建立 `internal/handler/gateway_handler.go`：REST API Handler（含 SSE）
- [✅] **T2.7** — 建立 `internal/handler/ws_handler.go`：WebSocket Handler
- [✅] **T2.8** — 單元測試：Gateway Repository Mock + Service 測試

### 📋 Phase 3: ESL Model 模組（V2 新增）

- [ ] **T3.1** — 完善 `internal/models/esl_model.go`：ESLModel 資料結構
- [ ] **T3.2** — 建立 `internal/repository/file/esl_model_repo.go`：ESLModel 檔案 Repository
- [ ] **T3.3** — 建立 `internal/service/esl_model_service.go`：ESLModel Service
- [ ] **T3.4** — 建立 `internal/handler/esl_model_handler.go`：ESLModel REST Handler
- [ ] **T3.5** — 建立範例 ESL Model 檔案 `data/esl_models/ESL-2.66-BW.model.json`
- [ ] **T3.6** — 單元測試：ESLModel FileRepo 測試

### 📋 Phase 4: Tag 模組

- [ ] **T4.1** — 更新 `internal/models/tag.go`：確認 ESLModel 欄位
- [ ] **T4.2** — 建立 `internal/models/dto/tag_dto.go`：CreateTagReq、UpdateTagReq
- [ ] **T4.3** — 建立 `internal/repository/mysql/tag_repo.go`：TagRepository 實作
- [ ] **T4.4** — 建立 `internal/service/tag_service.go`：TagService（含 RefreshTag 邏輯）
- [ ] **T4.5** — 建立 `internal/handler/tag_handler.go`：Tag REST Handler
- [ ] **T4.6** — 單元測試：Tag Service（RefreshTag 邏輯）

### 📋 Phase 5: Product 模組

- [ ] **T5.1** — 更新 `internal/models/product.go`：確認新結構
- [ ] **T5.2** — 建立 `internal/models/dto/product_dto.go`：CreateProductReq、UpdateProductReq
- [ ] **T5.3** — 建立 `internal/repository/mysql/product_repo.go`：ProductRepository 實作
- [ ] **T5.4** — 建立 `internal/service/product_service.go`：ProductService（含價格連動更新）
- [ ] **T5.5** — 建立 `internal/handler/product_handler.go`：Product REST Handler
- [ ] **T5.6** — 更新 migration：`000003_create_products_table.up.sql`
- [ ] **T5.7** — 單元測試：Product Service（價格連動邏輯）

### 📋 Phase 6: Discount Pattern 模組（V2 新增）

- [ ] **T6.1** — 確認 `internal/models/discount_pattern.go`：DiscountPattern Model
- [ ] **T6.2** — 建立 `internal/repository/mysql/discount_repo.go`：DiscountPatternRepository 實作
- [ ] **T6.3** — 建立 `internal/service/discount_service.go`：DiscountService
- [ ] **T6.4** — 建立 `internal/handler/discount_handler.go`：Discount REST Handler
- [ ] **T6.5** — 建立 migration：`000004_create_discount_patterns_table.up/down.sql`
- [ ] **T6.6** — 單元測試：DiscountPattern CRUD

### 📋 Phase 7: Layout 模組（取代 V1 Template）

- [ ] **T7.1** — 確認 `internal/models/layout.go`：Layout 結構（已部分完成）
- [ ] **T7.2** — 建立 `internal/models/dto/layout_dto.go`：CreateLayoutReq、UpdateLayoutReq
- [ ] **T7.3** — 完善 `internal/repository/file/layout_repo.go`：Layout FileRepository（已部分完成）
- [ ] **T7.4** — 建立 `internal/service/layout_service.go`：LayoutService
- [ ] **T7.5** — 建立 `internal/handler/layout_handler.go`：Layout REST + Preview Handler
- [ ] **T7.6** — 單元測試：Layout 載入與序列化

### 📋 Phase 8: Font 模組

- [ ] **T8.1** — 完善 `internal/repository/file/font_repo.go`：FontFileRepository（已部分完成）
- [ ] **T8.2** — 建立 `internal/service/font_service.go`：FontService
- [ ] **T8.3** — 建立 `internal/handler/font_handler.go`：Font Handler（上傳/下載/列表/預覽/刪除）
- [ ] **T8.4** — 單元測試：Font CRUD

### 📋 Phase 9: Layout 渲染引擎

- [ ] **T9.1** — 建立 `internal/service/render/engine.go`：RenderEngine 主入口
- [ ] **T9.2** — 建立 `internal/service/render/canvas.go`：Canvas 操作封裝
- [ ] **T9.3** — 完善 `internal/service/render/draw_text.go`：文字渲染（從 V2 drawTextElement.go 重構）
- [ ] **T9.4** — 完善 `internal/service/render/draw_image.go`：圖片渲染（從 V2 drawImageElement.go 重構）
- [ ] **T9.5** — 建立 `internal/service/render/draw_barcode.go`：條碼渲染（從 V1 移植）
- [ ] **T9.6** — 建立 `internal/service/render/draw_qrcode.go`：QR Code 渲染
- [ ] **T9.7** — 建立 `internal/service/render/draw_rect.go`：矩形背景渲染
- [ ] **T9.8** — 建立 `internal/service/render/draw_line.go`：線條渲染
- [ ] **T9.9** — 完善 `internal/service/render/color_convert.go`：顏色工具函式（從 V2 layout.go 移植）
- [ ] **T9.10** — 建立 `internal/service/render/esl_encoder.go`：ESL 二進位編碼（從 V1 encodeToESLFormatBase64 移植）
- [ ] **T9.11** — 建立 `internal/service/render/helpers.go`：旋轉、縮放等輔助函式
- [ ] **T9.12** — 單元測試：各元素渲染 + ESL 編碼

### 📋 Phase 10: Router 整合 + Main 入口

- [✅] **T10.1** — 建立 `internal/router/router.go`：完整路由設定（注入所有 Handler）
- [✅] **T10.2** — 重寫 `cmd/api/main.go`：完整 DI wiring（Config → DB → Repo → Service → Handler → Router）
- [✅] **T10.3** — 更新 `Dockerfile`：確認建構流程
- [✅] **T10.4** — 更新 `docker-compose.yml`：啟用 backend_v2 服務
- [✅] **T10.5** — 整合測試：所有 API 端點 E2E 測試

### 📋 Phase 11: 文件與優化

- [ ] **T11.1** — 加入 Swagger 註解，自動生成 API 文件
- [ ] **T11.2** — 撰寫 README.md（啟動方式、API 說明、開發指引）
- [ ] **T11.3** — 加入結構化日誌 (slog)
- [ ] **T11.4** — 效能優化：字體快取、Layout 快取
- [ ] **T11.5** — 安全性：輸入驗證強化、路徑遍歷防護

---

## 10. 開發優先順序與里程碑

### Milestone 1: 🏗️ 骨架搭建（Phase 1 + 10）
**預估工期**: 2-3 天  
**目標**: 專案可啟動、可連線 DB、路由可訪問  
**驗收標準**:
- `go build` 成功
- `GET /api/v2/health` 回傳 200
- MySQL 連線成功

### Milestone 2: 📡 Gateway + WebSocket（Phase 2）
**預估工期**: 3-4 天  
**目標**: Gateway CRUD + WS 連線管理 + SSE 狀態推播  
**驗收標準**:
- Gateway CRUD API 可運作
- Gateway Driver 可連線 WebSocket
- 前端可收到 SSE 狀態事件

### Milestone 3: 🏷️ Tag + Product + Discount（Phase 4 + 5 + 6）
**預估工期**: 4-5 天  
**目標**: 核心業務 CRUD 完成  
**驗收標準**:
- Tag / Product / Discount CRUD 可運作
- Product 價格變動可觸發關聯 Tag 更新

### Milestone 4: 🎨 Layout + Render Engine（Phase 3 + 7 + 8 + 9）
**預估工期**: 5-7 天  
**目標**: Layout JSON 驅動的圖片渲染引擎完成  
**驗收標準**:
- 可上傳/管理 Layout JSON
- `POST /api/v2/layouts/:id/preview` 回傳渲染後圖片
- Tag RefreshTag 使用 Layout 引擎渲染

### Milestone 5: 📚 文件 + 測試 + 部署（Phase 11）
**預估工期**: 2-3 天  
**目標**: 完整文件、測試覆蓋、Docker 部署  
**驗收標準**:
- Swagger API 文件可存取
- 單元測試覆蓋率 > 60%
- Docker Compose 可正常啟動

---

## 11. 技術債與改進項目

### 11.1 V2 目前已存在的問題（需修復）

| 問題 | 檔案 | 說明 |
|------|------|------|
| `main.go` 是測試程式碼 | `cmd/api/main.go` | 目前是測試用 main，需重寫為正式入口 |
| `drawTextElement.go` 背景色在文字之後繪製 | `service/layout/drawTextElement.go` | `draw.Draw(bgColor)` 應在 `DrawString` 之前 |
| `layout.go` 的 `GetFunctionData` 使用反射 | `service/layout/layout.go` | 效能差，應改為 `map[string]interface{}` 或指定型別 |
| `drawImageElement.go` 為空 | `service/layout/drawImageElement.go` | 尚未實作 |
| `service/layout.go` 渲染函式被註解 | `service/layout.go` | `RenderLayout()` 尚未實作 |
| `repository/mysql/` 為空目錄 | — | MySQL Repository 尚未實作 |
| `docs/` 為空目錄 | — | API 文件尚未建立 |
| Layout JSON 配色使用字串 "0"/"1" | `data/layouts/1.layout.json` | 應統一使用 `"#000000"` 格式或 `"black"`/`"white"` |
| `go.mod` 缺少核心依賴 | `go.mod` | 缺少 gin、gorm、websocket、uuid |

### 11.2 V1 遺留的技術債

| 項目 | 說明 |
|------|------|
| 無連線重試機制 | DB 連線失敗直接 Fatal，應加入指數退避重試 |
| 無 Graceful Shutdown | 未處理 SIGTERM，可能導致 WS 連線異常斷開 |
| 無請求速率限制 | API 無 Rate Limiting |
| 無認證機制 | 所有 API 皆為公開存取 |
| 無分頁 | 列表 API 一次回傳所有資料 |
| Tag MAC 格式未驗證 | 接受任意字串作為 MAC 地址 |
| WSManager 無重連機制 | Gateway 斷線後不會自動嘗試重連 |

### 11.3 未來擴展方向

- **批量操作 API**: 批次建立/更新 Product、批次刷新 Tag
- **排程刷新**: 定時自動刷新所有 Tag（如每日凌晨更新價格標籤）
- **事件日誌**: 記錄所有操作事件（Tag 刷新歷史、Gateway 連線歷史）
- **多語言支援**: Layout 支援多語言文字渲染
- **韌體 OTA**: 透過 Gateway 推送韌體更新到 Tag
- **Dashboard API**: 統計數據（在線 Gateway 數、同步狀態分佈等）

---

## 12. 部署與配置

### 12.1 環境變數

| 變數名 | 預設值 | 說明 |
|--------|--------|------|
| `DB_USER` | `root` | MySQL 使用者名稱 |
| `DB_PASS` | `root` | MySQL 密碼 |
| `DB_HOST` | `127.0.0.1` | MySQL 主機 |
| `DB_PORT` | `3306` | MySQL 連接埠 |
| `DB_NAME` | `esl_db` | MySQL 資料庫名稱 |
| `API_PORT` | `8087` | API 伺服器連接埠 |
| `DATA_DIR` | `./data` | 資料目錄路徑 |
| `LOG_LEVEL` | `info` | 日誌等級 (debug/info/warn/error) |

### 12.2 Docker Compose 配置

```yaml
backend_v2:
  build: ./backend_v2
  ports:
    - "8087:8087"
  environment:
    - DB_USER=root
    - DB_PASS=root
    - DB_HOST=database
    - DB_PORT=3306
    - DB_NAME=esl_db
    - API_PORT=8087
    - DATA_DIR=/data
  volumes:
    - esl_v2_data:/data
  depends_on:
    - database
  extra_hosts:
    - "host.docker.internal:host-gateway"
```

### 12.3 Data Volume 結構

```
/data/
├── fonts/
│   ├── NotoSansTC-VariableFont_wght.ttf
│   ├── GoogleSans-VariableFont_GRAD,opsz,wght.ttf
│   └── GoogleSans-Italic-VariableFont_GRAD,opsz,wght.ttf
├── layouts/
│   ├── 1.layout.json
│   └── logo.png
├── esl_models/
│   ├── ESL-2.66-BW.model.json
│   ├── ESL-2.13-BWR.model.json
│   └── ...
├── firmware/
│   └── (ESL 韌體檔案)
└── logs/
    └── app.log
```

---

## 附錄 A: ESL 二進位協定（從 V1 移植）

```
Frame Format:
┌──────┬──────┬──────────┬─────┬────────┬──────────┬───────┐
│ 0xAA │ 0x55 │ MAC (6B) │ CMD │ LEN(2B)│ Payload  │CRC(2B)│
└──────┴──────┴──────────┴─────┴────────┴──────────┴───────┘

Commands:
  0x01 Ping        → 0x02 Pong
  0x10 ImageMeta   → 0x11 ImageMetaAck
  0x12 ImageChunk  → 0x13 ImageChunkAck
  0x14 Refresh     → 0x15 RefreshAck
  0x20 Disconnect  → 0x21 DisconnectAck

CRC-16/CCITT-FALSE: poly=0x1021, init=0xFFFF
計算範圍: MAC → Payload (不含 Header 與 CRC 本身)
```

---

## 附錄 B: Layout JSON Schema 範例

```json
{
  "id": "price-tag-266",
  "name": "2.66吋價格標籤",
  "width": 296,
  "height": 152,
  "panel_model": "ESL-2.66-E05WRAA",
  "layout_config": [
    {
      "type": "image",
      "function_id": "logo",
      "x": 10, "y": 10,
      "width": 50, "height": 50,
      "alignment": "center",
      "background_color": "#FFFFFF",
      "src": "logo.png"
    },
    {
      "type": "text",
      "function_id": "product_name",
      "preview_value": "商品名稱",
      "x": 60, "y": 10,
      "width": 226, "height": 24,
      "font": "NotoSansTC-VariableFont_wght.ttf",
      "font_size": 24,
      "color": "#000000",
      "font_color": "#000000",
      "background_color": "#FFFFFF",
      "alignment": "center",
      "bold": false,
      "italic": false,
      "underline": false
    },
    {
      "type": "text",
      "function_id": "product_price",
      "preview_value": "99.99",
      "x": 10, "y": 60,
      "width": 276, "height": 40,
      "font": "NotoSansTC-VariableFont_wght.ttf",
      "font_size": 36,
      "font_color": "#FF0000",
      "background_color": "#FFFFFF",
      "alignment": "right",
      "bold": true,
      "italic": false,
      "underline": false,
      "decimal_places": 2
    }
  ]
}
```

---

## 附錄 C: ESL Model JSON Schema 範例

```json
{
  "id": "ESL-2.66-BW",
  "name": "2.66吋黑白電子標籤",
  "width": 296,
  "height": 152,
  "color_mode": "BW",
  "panel_size": "2.66"
}
```

```json
{
  "id": "ESL-4.2-BWR",
  "name": "4.2吋三色電子標籤",
  "width": 400,
  "height": 300,
  "color_mode": "BWR",
  "panel_size": "4.2"
}
```

---

> **文件結束** — 本文件將隨開發進度持續更新。
