# TAS-ESL RESTful API 技術文件

**版本:** V2.0  
**日期:** 2025-06-20  
**Base URL:** `http://<server-ip>:8080/api/v2`  
**專案:** TAS-ESL 電子貨架標籤管理系統

---

## 目錄

1. [簡介](#1-簡介)
2. [通用規範](#2-通用規範)
3. [健康檢查 API](#3-健康檢查-api)
4. [閘道器管理 API](#4-閘道器管理-api)
5. [電子標籤管理 API](#5-電子標籤管理-api)
6. [商品管理 API](#6-商品管理-api)
7. [版面設計 API](#7-版面設計-api)
8. [字體管理 API](#8-字體管理-api)
9. [ESL 型號管理 API](#9-esl-型號管理-api)
10. [折扣模式 API](#10-折扣模式-api)
11. [WebSocket 通訊](#11-websocket-通訊)
12. [Server-Sent Events (SSE)](#12-server-sent-events-sse)
13. [錯誤碼對照表](#13-錯誤碼對照表)

---

## 1. 簡介

TAS-ESL 後端 API 採用 **RESTful** 架構風格設計，所有端點皆以 `/api/v2` 為前綴。API 提供完整的電子貨架標籤管理功能，包括：

- **商品管理**: CRUD 商品資訊，價格修改自動觸發標籤更新
- **標籤管理**: 綁定商品、手動刷新、監控狀態
- **閘道器管理**: 新增/刪除閘道器，即時監控在線狀態
- **版面設計**: 視覺化編輯器配置、預覽渲染
- **即時通訊**: WebSocket（後端 ↔ 閘道器驅動）、SSE（後端 → 前端）

---

## 2. 通用規範

### 2.1 請求格式

**Content-Type**: 
- POST/PUT: `application/json`
- File Upload: `multipart/form-data`

**編碼**: UTF-8

### 2.2 回應格式

所有 API 回應統一採用 JSON 格式：

**成功回應**:

```json
{
  "code": 200,
  "message": "success",
  "data": { /* 業務數據 */ }
}
```

**錯誤回應**:

```json
{
  "code": 400,
  "message": "invalid request parameter",
  "error": "field 'name' is required"
}
```

### 2.3 HTTP 狀態碼

| 狀態碼 | 說明 |
|--------|------|
| 200 | 請求成功 |
| 201 | 資源建立成功 |
| 400 | 請求參數錯誤 |
| 404 | 資源不存在 |
| 409 | 資源衝突（例：MAC 位址重複） |
| 500 | 伺服器內部錯誤 |

### 2.4 分頁參數（適用於 List 類 API）

| 參數 | 類型 | 預設值 | 說明 |
|------|------|--------|------|
| `page` | int | 1 | 頁碼（從 1 開始） |
| `page_size` | int | 20 | 每頁筆數（最大 100） |

**回應結構**:

```json
{
  "code": 200,
  "data": {
    "items": [ /* 資料陣列 */ ],
    "total": 156,
    "page": 1,
    "page_size": 20
  }
}
```

### 2.5 時間格式

統一採用 **ISO 8601** 格式：`2025-06-20T14:30:00Z`

---

## 3. 健康檢查 API

### 3.1 健康檢查

**功能**: 檢查後端服務是否正常運行

**端點**: `GET /api/v2/health`

**請求參數**: 無

**回應範例**:

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "status": "ok",
    "timestamp": "2025-06-20T14:30:00Z",
    "version": "v2.0.1"
  }
}
```

---

## 4. 閘道器管理 API

### 4.1 列出所有閘道器

**端點**: `GET /api/v2/gateways`

**請求參數**: 無

**回應範例**:

```json
{
  "code": 200,
  "data": [
    {
      "id": "gw-uuid-1234-5678",
      "name": "閘道器 1 號",
      "ip_address": "192.168.1.100",
      "status": "online",
      "last_seen_at": "2025-06-20T14:25:00Z",
      "created_at": "2025-01-15T08:00:00Z"
    },
    {
      "id": "gw-uuid-abcd-efgh",
      "name": "閘道器 2 號",
      "ip_address": "192.168.1.101",
      "status": "offline",
      "last_seen_at": "2025-06-19T18:30:00Z",
      "created_at": "2025-02-10T09:30:00Z"
    }
  ]
}
```

### 4.2 獲取單一閘道器

**端點**: `GET /api/v2/gateways/:id`

**路徑參數**:
- `id` (string): 閘道器 UUID

**回應範例**: 同 4.1 單一物件

### 4.3 新增閘道器

**端點**: `POST /api/v2/gateways`

**請求 Body**:

```json
{
  "name": "閘道器 3 號",
  "ip_address": "192.168.1.102"
}
```

**欄位說明**:
- `name` (string, required): 閘道器名稱
- `ip_address` (string, required): IP 位址（格式：IPv4）

**回應範例**:

```json
{
  "code": 201,
  "message": "gateway created successfully",
  "data": {
    "id": "gw-uuid-new-gateway",
    "name": "閘道器 3 號",
    "ip_address": "192.168.1.102",
    "status": "offline",
    "created_at": "2025-06-20T14:35:00Z"
  }
}
```

### 4.4 更新閘道器

**端點**: `PUT /api/v2/gateways/:id`

**路徑參數**:
- `id` (string): 閘道器 UUID

**請求 Body**:

```json
{
  "name": "閘道器 3 號（一樓）",
  "ip_address": "192.168.1.102"
}
```

**回應**: HTTP 200，回傳更新後的閘道器物件

### 4.5 刪除閘道器

**端點**: `DELETE /api/v2/gateways/:id`

**路徑參數**:
- `id` (string): 閘道器 UUID

**回應**:

```json
{
  "code": 200,
  "message": "gateway deleted successfully"
}
```

**注意**: 刪除閘道器將同時解除所有關聯標籤的綁定

---

## 5. 電子標籤管理 API

### 5.1 列出所有標籤

**端點**: `GET /api/v2/tags`

**查詢參數**:
- `gateway_id` (string, optional): 篩選特定閘道器的標籤
- `sync_status` (string, optional): 篩選同步狀態（`pending`, `synced`, `failed`）

**回應範例**:

```json
{
  "code": 200,
  "data": [
    {
      "mac_address": "1A:2B:3C:4D:5E:6F",
      "gateway_id": "gw-uuid-1234-5678",
      "product_id": "101",
      "template_id": "tpl-uuid-abcd",
      "esl_model_id": "ESL-2.66-BW",
      "screen_size": "2.66",
      "color_type": "BW",
      "battery_voltage": 3.0,
      "refresh_count": 152,
      "firmware_version": "v1.2.3",
      "current_image_url": "/static/images/tag_1A2B3C4D5E6F.bmp",
      "sync_status": "synced",
      "last_refresh_at": "2025-06-20T10:15:00Z",
      "last_heartbeat_at": "2025-06-20T14:20:00Z"
    }
  ]
}
```

### 5.2 獲取單一標籤

**端點**: `GET /api/v2/tags/:mac`

**路徑參數**:
- `mac` (string): 標籤 MAC 位址（格式：`1A:2B:3C:4D:5E:6F`）

**回應範例**: 同 5.1 單一物件

### 5.3 新增標籤

**端點**: `POST /api/v2/tags`

**請求 Body**:

```json
{
  "mac_address": "AA:BB:CC:DD:EE:FF",
  "gateway_id": "gw-uuid-1234-5678",
  "esl_model_id": "ESL-2.66-BW",
  "template_id": "tpl-uuid-default"
}
```

**欄位說明**:
- `mac_address` (string, required): 藍牙 MAC 位址（唯一鍵）
- `gateway_id` (string, required): 所屬閘道器 UUID
- `esl_model_id` (string, required): ESL 型號 ID
- `template_id` (string, required): 預設版面 UUID
- `product_id` (string, optional): 綁定商品 ID（可稍後綁定）

**回應**: HTTP 201，回傳新建標籤物件

### 5.4 更新標籤（綁定商品）

**端點**: `PUT /api/v2/tags/:mac`

**請求 Body**:

```json
{
  "product_id": "101",
  "template_id": "tpl-uuid-promo"
}
```

**回應**: HTTP 200

**副作用**: 綁定商品後，系統自動觸發標籤畫面更新（依 `template_id` 渲染新圖片並推送）

### 5.5 刪除標籤

**端點**: `DELETE /api/v2/tags/:mac`

**路徑參數**:
- `mac` (string): 標籤 MAC 位址

**回應**: HTTP 200

### 5.6 手動刷新標籤

**端點**: `POST /api/v2/tags/:mac/refresh`

**路徑參數**:
- `mac` (string): 標籤 MAC 位址

**請求 Body** (optional):

```json
{
  "refresh_mode": "full"
}
```

**欄位說明**:
- `refresh_mode` (string, optional): `full` 或 `partial`，預設 `full`

**回應**:

```json
{
  "code": 200,
  "message": "refresh task submitted",
  "data": {
    "mac_address": "1A:2B:3C:4D:5E:6F",
    "status": "pending"
  }
}
```

**說明**: 此 API 立即返回，實際刷新在背景執行（約 20 秒完成）

---

## 6. 商品管理 API

### 6.1 列出所有商品

**端點**: `GET /api/v2/products`

**查詢參數**:
- `page` (int, optional): 頁碼
- `page_size` (int, optional): 每頁筆數

**回應範例**:

```json
{
  "code": 200,
  "data": {
    "items": [
      {
        "id": 101,
        "name": "義美小泡芙（巧克力口味）",
        "description": "經典零食，香濃巧克力內餡",
        "price": 35.0,
        "original_price": 40.0,
        "discount_pattern_id": "[\"discount-01\"]",
        "barcode": "4710023451234",
        "stock_status": "sufficient",
        "extra_data": "{\"origin\": \"台灣\"}",
        "created_at": "2025-01-10T08:00:00Z",
        "updated_at": "2025-06-15T10:30:00Z"
      }
    ],
    "total": 156,
    "page": 1,
    "page_size": 20
  }
}
```

### 6.2 獲取單一商品

**端點**: `GET /api/v2/products/:id`

**路徑參數**:
- `id` (int): 商品 ID

**回應範例**: 同 6.1 單一物件

### 6.3 新增商品

**端點**: `POST /api/v2/products`

**請求 Body**:

```json
{
  "name": "可口可樂 330ml",
  "description": "經典可樂，冰涼暢快",
  "price": 25.0,
  "original_price": 30.0,
  "barcode": "4902430123456",
  "stock_status": "sufficient",
  "extra_data": "{\"caffeine\": true}"
}
```

**欄位說明**:
- `name` (string, required): 商品名稱
- `description` (string, optional): 商品描述
- `price` (float, required): 售價
- `original_price` (float, optional): 原價（用於顯示折扣）
- `barcode` (string, optional): 條碼
- `stock_status` (string, optional): 庫存狀態（`sufficient`, `low`, `out_of_stock`）
- `extra_data` (string, optional): JSON 字串，儲存額外資訊

**回應**: HTTP 201，回傳新建商品物件

### 6.4 更新商品

**端點**: `PUT /api/v2/products/:id`

**請求 Body**: 同 6.3

**回應**: HTTP 200

**副作用**: 若修改 `price` 或 `name`，系統自動觸發所有綁定此商品的標籤更新畫面

### 6.5 刪除商品

**端點**: `DELETE /api/v2/products/:id`

**路徑參數**:
- `id` (int): 商品 ID

**回應**: HTTP 200

**注意**: 刪除商品將同時解除所有標籤的綁定（`product_id` 設為 `NULL`）

---

## 7. 版面設計 API

### 7.1 列出所有版面

**端點**: `GET /api/v2/layouts`

**回應範例**:

```json
{
  "code": 200,
  "data": [
    {
      "id": "tpl-uuid-001",
      "name": "標準價格版面（2.66\" BW）",
      "width": 296,
      "height": 152,
      "color_mode": "BW",
      "esl_model_id": "ESL-2.66-BW",
      "elements": [
        {
          "id": "elem-1",
          "type": "text",
          "x": 10,
          "y": 20,
          "width": 276,
          "height": 40,
          "content": "{{product_name}}",
          "font_family": "NotoSansTC-Bold.ttf",
          "font_size": 32,
          "color": "black",
          "align": "center"
        },
        {
          "id": "elem-2",
          "type": "text",
          "x": 10,
          "y": 80,
          "width": 276,
          "height": 60,
          "content": "${{price}}",
          "font_family": "NotoSansTC-Bold.ttf",
          "font_size": 48,
          "color": "black",
          "align": "center"
        }
      ],
      "created_at": "2025-03-01T10:00:00Z"
    }
  ]
}
```

### 7.2 獲取單一版面

**端點**: `GET /api/v2/layouts/:id`

**路徑參數**:
- `id` (string): 版面 UUID

**回應範例**: 同 7.1 單一物件

### 7.3 新增版面

**端點**: `POST /api/v2/layouts`

**請求 Body**:

```json
{
  "name": "促銷版面（2.13\" BWR）",
  "width": 250,
  "height": 122,
  "color_mode": "BWR",
  "esl_model_id": "ESL-2.13-BWR",
  "elements": [
    {
      "id": "elem-1",
      "type": "text",
      "x": 5,
      "y": 10,
      "width": 240,
      "height": 30,
      "content": "{{product_name}}",
      "font_family": "NotoSansTC-Regular.ttf",
      "font_size": 20,
      "color": "black",
      "align": "left"
    },
    {
      "id": "elem-2",
      "type": "text",
      "x": 5,
      "y": 50,
      "width": 120,
      "height": 60,
      "content": "${{price}}",
      "font_family": "NotoSansTC-Bold.ttf",
      "font_size": 40,
      "color": "red",
      "align": "center"
    }
  ]
}
```

**欄位說明**:
- `name` (string, required): 版面名稱
- `width`, `height` (int, required): 版面尺寸（像素）
- `color_mode` (string, required): 色彩模式（`BW`, `BWR`, `BWYR`）
- `esl_model_id` (string, required): 對應 ESL 型號
- `elements` (array, required): 版面元素陣列

**元素類型**:
- `text`: 文字元素
- `image`: 圖片元素
- `barcode`: 條碼元素

**模板變數**（用於 `content` 欄位）:
- `{{product_name}}`: 商品名稱
- `{{price}}`: 售價
- `{{original_price}}`: 原價
- `{{barcode}}`: 條碼
- `{{description}}`: 商品描述

**回應**: HTTP 201，回傳新建版面物件

### 7.4 更新版面

**端點**: `PUT /api/v2/layouts/:id`

**請求 Body**: 同 7.3

**回應**: HTTP 200

### 7.5 刪除版面

**端點**: `DELETE /api/v2/layouts/:id`

**路徑參數**:
- `id` (string): 版面 UUID

**回應**: HTTP 200

**注意**: 無法刪除正在被標籤使用的版面（會返回 HTTP 409 衝突）

### 7.6 版面預覽

**端點**: `POST /api/v2/layouts/:id/preview`

**路徑參數**:
- `id` (string): 版面 UUID

**請求 Body**:

```json
{
  "product_id": 101
}
```

**欄位說明**:
- `product_id` (int, required): 用於渲染的商品 ID

**回應**:

```
Content-Type: image/bmp
Binary Image Data (BMP 格式)
```

**說明**: 此 API 回傳渲染後的圖片二進位資料，前端可直接顯示於 `<img>` 標籤

---

## 8. 字體管理 API

### 8.1 列出所有字體

**端點**: `GET /api/v2/fonts`

**回應範例**:

```json
{
  "code": 200,
  "data": [
    {
      "filename": "NotoSansTC-Bold.ttf",
      "size": 3245678,
      "uploaded_at": "2025-02-15T09:00:00Z"
    },
    {
      "filename": "NotoSansTC-Regular.ttf",
      "size": 2987456,
      "uploaded_at": "2025-02-15T09:05:00Z"
    }
  ]
}
```

### 8.2 上傳字體

**端點**: `POST /api/v2/fonts/upload`

**Content-Type**: `multipart/form-data`

**請求參數**:
- `file` (file, required): 字體檔案（支援 `.ttf`, `.otf`）

**回應**:

```json
{
  "code": 201,
  "message": "font uploaded successfully",
  "data": {
    "filename": "CustomFont-Bold.ttf",
    "size": 1234567
  }
}
```

### 8.3 下載字體

**端點**: `GET /api/v2/fonts/:filename`

**路徑參數**:
- `filename` (string): 字體檔案名稱

**回應**: 字體檔案二進位資料

### 8.4 字體預覽

**端點**: `GET /api/v2/fonts/:filename/preview`

**路徑參數**:
- `filename` (string): 字體檔案名稱

**查詢參數**:
- `text` (string, optional): 預覽文字，預設 `ABCDEFG 中文測試`

**回應**: PNG 圖片（文字渲染預覽）

### 8.5 刪除字體

**端點**: `DELETE /api/v2/fonts/:filename`

**路徑參數**:
- `filename` (string): 字體檔案名稱

**回應**: HTTP 200

---

## 9. ESL 型號管理 API

### 9.1 列出所有 ESL 型號

**端點**: `GET /api/v2/esl-models`

**回應範例**:

```json
{
  "code": 200,
  "data": [
    {
      "id": "ESL-2.13-BW",
      "name": "2.13 吋黑白電子紙",
      "width": 250,
      "height": 122,
      "color_mode": "BW",
      "dpi": 150,
      "manufacturer": "某某科技",
      "notes": "適用於小型商品標籤"
    },
    {
      "id": "ESL-2.66-BW",
      "name": "2.66 吋黑白電子紙",
      "width": 296,
      "height": 152,
      "color_mode": "BW",
      "dpi": 150,
      "manufacturer": "某某科技",
      "notes": "標準尺寸，最常用"
    }
  ]
}
```

### 9.2 獲取單一 ESL 型號

**端點**: `GET /api/v2/esl-models/:id`

**路徑參數**:
- `id` (string): ESL 型號 ID

**回應範例**: 同 9.1 單一物件

### 9.3 新增 ESL 型號

**端點**: `POST /api/v2/esl-models`

**請求 Body**:

```json
{
  "id": "ESL-4.2-BWR",
  "name": "4.2 吋三色電子紙",
  "width": 400,
  "height": 300,
  "color_mode": "BWR",
  "dpi": 150,
  "manufacturer": "某某科技",
  "notes": "大型促銷標籤"
}
```

**回應**: HTTP 201

### 9.4 更新 ESL 型號

**端點**: `PUT /api/v2/esl-models/:id`

**請求 Body**: 同 9.3

**回應**: HTTP 200

### 9.5 刪除 ESL 型號

**端點**: `DELETE /api/v2/esl-models/:id`

**路徑參數**:
- `id` (string): ESL 型號 ID

**回應**: HTTP 200

---

## 10. 折扣模式 API

### 10.1 列出所有折扣模式

**端點**: `GET /api/v2/discounts`

**回應範例**:

```json
{
  "code": 200,
  "data": [
    {
      "id": "discount-01",
      "name": "第二件半價",
      "type": "quantity_discount",
      "rules": {
        "buy": 2,
        "get_discount": 0.5
      },
      "active": true,
      "created_at": "2025-03-10T10:00:00Z"
    }
  ]
}
```

### 10.2 獲取單一折扣模式

**端點**: `GET /api/v2/discounts/:id`

**路徑參數**:
- `id` (string): 折扣模式 ID

**回應範例**: 同 10.1 單一物件

### 10.3 新增折扣模式

**端點**: `POST /api/v2/discounts`

**請求 Body**:

```json
{
  "name": "買一送一",
  "type": "buy_one_get_one",
  "rules": {
    "buy": 1,
    "get": 1
  },
  "active": true
}
```

**回應**: HTTP 201

### 10.4 更新折扣模式

**端點**: `PUT /api/v2/discounts/:id`

**請求 Body**: 同 10.3

**回應**: HTTP 200

### 10.5 刪除折扣模式

**端點**: `DELETE /api/v2/discounts/:id`

**路徑參數**:
- `id` (string): 折扣模式 ID

**回應**: HTTP 200

---

## 11. WebSocket 通訊

### 11.1 閘道器連線端點

**端點**: `WS /api/v2/ws/gateways/:id`

**路徑參數**:
- `id` (string): 閘道器 UUID

**說明**: 閘道器驅動程式透過此端點建立 WebSocket 長連線，接收後端下發的圖片推送指令

**二進位協定格式**: 參見《USB CDC 通訊協定規格書》（封包格式與 USB CDC 完全相同）

**心跳機制**:
- 後端每 30 秒發送 Ping 幀
- 閘道器需在 10 秒內回應 Pong 幀
- 超時未回應則標記為 offline，斷開連線

**連線生命週期**:

```
1. 閘道器驅動啟動 → WebSocket 握手
2. 握手成功 → 後端更新閘道器狀態為 online
3. 後端推送圖片任務 → 閘道器驅動接收並轉發至 nRF5340 Dongle
4. 閘道器回傳標籤狀態 → 後端更新資料庫
5. 連線斷開 → 後端標記為 offline，觸發 SSE 通知前端
```

---

## 12. Server-Sent Events (SSE)

### 12.1 訂閱閘道器狀態事件

**端點**: `GET /api/v2/gateways/events`

**協定**: Server-Sent Events (SSE)

**說明**: 前端透過此端點訂閱閘道器狀態變更事件（上線/離線）

**回應格式**:

```
Content-Type: text/event-stream

event: gateway_online
data: {"id": "gw-uuid-1234-5678", "status": "online", "timestamp": "2025-06-20T14:30:00Z"}

event: gateway_offline
data: {"id": "gw-uuid-1234-5678", "status": "offline", "timestamp": "2025-06-20T14:35:00Z"}
```

**前端訂閱範例** (JavaScript):

```javascript
const eventSource = new EventSource('http://localhost:8080/api/v2/gateways/events');

eventSource.addEventListener('gateway_online', (event) => {
  const data = JSON.parse(event.data);
  console.log(`閘道器 ${data.id} 上線了`);
  // 更新 UI 狀態徽章為綠色
});

eventSource.addEventListener('gateway_offline', (event) => {
  const data = JSON.parse(event.data);
  console.log(`閘道器 ${data.id} 離線了`);
  // 更新 UI 狀態徽章為灰色
});
```

---

## 13. 錯誤碼對照表

| 錯誤碼 | HTTP 狀態碼 | 說明 | 範例訊息 |
|--------|------------|------|---------|
| 1001 | 400 | 請求參數缺失 | "field 'name' is required" |
| 1002 | 400 | 請求參數格式錯誤 | "invalid MAC address format" |
| 1003 | 400 | 請求參數值不合法 | "price must be greater than 0" |
| 2001 | 404 | 資源不存在 | "product not found" |
| 2002 | 404 | 閘道器不存在 | "gateway not found" |
| 2003 | 404 | 標籤不存在 | "tag not found" |
| 3001 | 409 | 資源衝突（重複） | "MAC address already exists" |
| 3002 | 409 | 資源正在使用中 | "template is in use by tags" |
| 4001 | 500 | 資料庫錯誤 | "database connection failed" |
| 4002 | 500 | 渲染引擎錯誤 | "failed to generate image" |
| 4003 | 500 | WebSocket 連線失敗 | "gateway connection lost" |
| 5001 | 503 | 服務暫時不可用 | "service is under maintenance" |

---

## 14. 附錄：完整請求範例

### 14.1 修改商品價格並觸發標籤自動更新

```bash
# 1. 修改商品售價
curl -X PUT http://localhost:8080/api/v2/products/101 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "義美小泡芙（巧克力口味）",
    "price": 32.0,
    "original_price": 40.0
  }'

# 回應：HTTP 200
# 副作用：後端自動查詢綁定此商品的所有標籤，依版面渲染新圖片並推送至閘道器

# 2. 查看標籤同步狀態
curl http://localhost:8080/api/v2/tags/1A:2B:3C:4D:5E:6F

# 回應：
# {
#   "code": 200,
#   "data": {
#     "mac_address": "1A:2B:3C:4D:5E:6F",
#     "sync_status": "pending",  ← 初始為 pending
#     ...
#   }
# }

# 3. 約 20 秒後再次查詢
curl http://localhost:8080/api/v2/tags/1A:2B:3C:4D:5E:6F

# 回應：
# {
#   "code": 200,
#   "data": {
#     "mac_address": "1A:2B:3C:4D:5E:6F",
#     "sync_status": "synced",  ← 更新完成
#     "last_refresh_at": "2025-06-20T14:35:12Z",
#     ...
#   }
# }
```

### 14.2 建立新版面並綁定至標籤

```bash
# 1. 上傳字體（若尚未上傳）
curl -X POST http://localhost:8080/api/v2/fonts/upload \
  -F "file=@NotoSansTC-Bold.ttf"

# 2. 建立版面
curl -X POST http://localhost:8080/api/v2/layouts \
  -H "Content-Type: application/json" \
  -d '{
    "name": "促銷版面 A",
    "width": 296,
    "height": 152,
    "color_mode": "BW",
    "esl_model_id": "ESL-2.66-BW",
    "elements": [
      {
        "id": "elem-1",
        "type": "text",
        "x": 10, "y": 10, "width": 276, "height": 50,
        "content": "{{product_name}}",
        "font_family": "NotoSansTC-Bold.ttf",
        "font_size": 28,
        "color": "black",
        "align": "center"
      },
      {
        "id": "elem-2",
        "type": "text",
        "x": 10, "y": 70, "width": 276, "height": 70,
        "content": "${{price}}",
        "font_family": "NotoSansTC-Bold.ttf",
        "font_size": 56,
        "color": "black",
        "align": "center"
      }
    ]
  }'

# 回應：HTTP 201
# {
#   "code": 201,
#   "data": {
#     "id": "tpl-uuid-new",
#     ...
#   }
# }

# 3. 更新標籤使用新版面
curl -X PUT http://localhost:8080/api/v2/tags/1A:2B:3C:4D:5E:6F \
  -H "Content-Type: application/json" \
  -d '{
    "template_id": "tpl-uuid-new"
  }'

# 回應：HTTP 200
# 副作用：標籤自動使用新版面重新渲染並更新
```

---

## 15. 版本歷史

| 版本 | 日期 | 變更說明 |
|------|------|---------|
| V2.0 | 2025-06-20 | 初版發佈，涵蓋完整 RESTful API、WebSocket、SSE 規範 |

---

**文件維護**: 蔡丞銳、林元隆、洪嘉賢  
**審核**: 黃科偉 教授  
**最後更新**: 2025-06-20
