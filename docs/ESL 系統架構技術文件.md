# **電子紙標籤 (ESL) 後台管理系統 \- 架構設計技術文件**

## **1\. 系統概述**

本系統專為電子紙標籤 (Electronic Shelf Label, ESL) 所設計，負責標籤內容更新、狀態監控與藍芽閘道器 (Gateway) 之管理。 考量到系統需兼顧「Web 服務的高可攜性/易部署性」與「底層硬體通訊的穩定性」，本系統採用 **混合式邊緣運算架構 (Hybrid Edge Architecture)**。Web 服務器與資料庫全面容器化 (Dockerized)，而藍芽閘道驅動程式則直接運行於實體主機 (Ubuntu) 之上，兩者透過 HTTP API 進行跨環境通訊。

### **1.1 運行環境配置**

* **硬體設備**: Intel N300 系列迷你主機  
* **作業系統**: Ubuntu Linux  
* **閘道器硬體介面**: USB (Virtual COM)

## **2\. 系統架構設計**

### **2.1 架構拓撲圖**

\[ Intel N300 實體主機 (Ubuntu) \]  
  │  
  ├── 1\. 藍芽閘道驅動 (Gateway Driver) \- 運行於 Host  
  │      ├─ 語言: Go (Golang)  
  │      ├─ 介面: USB (Virtual COM, /dev/ttyUSB0)  
  │      ├─ 管理: systemd 背景守護行程  
  │      └─ 職責: 透過私有協議與 ESL 硬體通訊，並轉譯為 HTTP API 與後端交互  
  │  
  ├── \[ Docker Compose 虛擬網路環境 \]  
  │      │  
  │      ├── 2\. 前端管理介面 (Frontend)  
  │      │      ├─ 技術: React \+ Nginx  
  │      │      └─ Port: 3000 (對外開放)  
  │      │  
  │      ├── 3\. 後端核心 API (Backend)  
  │      │      ├─ 技術: Go (Golang)  
  │      │      ├─ Port: 8080 (對外開放)  
  │      │      └─ 職責: 處理前端請求、業務邏輯、與 Gateway 交互、讀寫資料庫  
  │      │  
  │      └── 4\. 關聯式資料庫 (Database)  
  │             ├─ 技術: MySQL 8.0 (或 PostgreSQL)  
  │             ├─ Port: 內部網段 (不對外開放)  
  │             └─ 儲存: 透過 Docker Volume 掛載至主機硬碟確保資料持久化

## **3\. 網路與通訊機制**

此架構的核心在於「容器」與「實體主機」間的網路路由配置：

### **3.1 主機 (Gateway) 呼叫 容器 (Backend)**

* **方向**: Gateway Driver 收到硬體回報 (如：標籤電量、更新成功通知) 後，上傳至後端。  
* **通訊方式**: Gateway 直接發送 HTTP POST 請求至 http://localhost:8080/api/...。

### **3.2 容器 (Backend) 呼叫 主機 (Gateway)**

* **方向**: 後端收到前端介面的要求 (如：派發新畫面給特定標籤) 後，將指令下發給 Gateway。  
* **通訊方式**:  
  1. Docker Compose 需設定 extra\_hosts: \["host.docker.internal:host-gateway"\]。  
  2. 後端 Go 程式發送 HTTP POST 請求至 http://host.docker.internal:\<Gateway\_Port\>/api/...。

### **3.3 Gateway 與 硬體通訊**

* **通訊方式**: USB 虛擬序列埠 (Virtual COM Port)。  
* **配置**: Go 程式使用 go.bug.st/serial 套件監聽 /dev/ttyUSBx，解析私有協議 (Proprietary Protocol) 的 Byte 流。

## **4\. 專案原始碼結構 (Monorepo)**

本系統採用單一儲存庫 (Monorepo) 管理，確保前後端與硬體驅動版本同步：

my-esl-project/  
 ├── docker-compose.yml       \# 容器環境編排設定  
 ├── .env.example             \# 環境變數範本 (DB 密碼等)  
 ├── .gitignore               \# Git 忽略清單 (排除執行檔、node\_modules)  
 │  
 ├── frontend/                \# 【前端工程】  
 │    ├── package.json  
 │    ├── src/                \# React 原始碼  
 │    └── Dockerfile          \# Multi-stage build (Node 建置 \-\> Nginx 部署)  
 │  
 ├── backend/                 \# 【後端工程】  
 │    ├── cmd/  
 │    │   └── api/  
 │    │       └── main.go             \# API 伺服器程式進入點，負責初始化配置、依賴注入與啟動 Server  
 │    ├── internal/                    \# 專案私有程式碼，外部無法引用  
 │    │   ├── config/                  \# 設定檔管理 (解析環境變數或 config.yaml)  
 │    │   │   └── config.go  
 │    │   ├── models/                  \# 資料模型 (Data Models)，如 ESL、Gateway、User 等 Struct  
 │    │   │   └── esl.go  
 │    │   ├── repository/              \# 資料庫操作層 (Data Access Layer)，封裝對 MySQL 的 CRUD  
 │    │   │   └── mysql/  
 │    │   │       └── esl_repo.go  
 │    │   ├── service/                 \# 業務邏輯層 (Business Logic Layer)  
 │    │   │   └── esl_service.go  
 │    │   ├── handler/                 \# HTTP 請求處理層 (Controllers)  
 │    │   │   ├── api_frontend.go      \# 處理來自 Frontend 的 API 請求  
 │    │   │   └── api_gateway.go       \# 處理來自 Gateway 的 Webhook/Callback 請求  
 │    │   ├── router/                  \# API 路由設定  
 │    │   │   └── router.go  
 │    │   └── gateway_client/          \# 向 host 上的 Gateway 發送指令的 HTTP Client  
 │    │       └── client.go  
 │    ├── pkg/                         \# 共用模組 (可被重用的套件，例如 Logger、Error Handling 等)  
 │    │   ├── logger/  
 │    │   └── utils/  
 │    ├── migrations/                  \# 資料庫遷移檔 (SQL 腳本，如 CREATE TABLE 等)  
 │    │   ├── 000001_init_schema.up.sql  
 │    │   └── 000001_init_schema.down.sql  
 │    ├── Dockerfile                   \# 用於建立後端 API 伺服器容器的 Multi-stage 腳本  
 │    ├── go.mod                       \# Go 模組依賴管理  
 │    └── go.sum  
 │    
 └── gateway-driver/          \# 【硬體驅動工程】  
      ├── go.mod  
      ├── main.go             \# Serial 讀取與 HTTP 轉發邏輯  
      ├── protocol/           \# 私有協議解析模組 (Byte \<-\> Struct)  
      └── esl-gateway.service \# Ubuntu systemd 服務設定檔

## **5\. 部署與運行指南**

### **5.1 系統環境準備 (Ubuntu 主機)**

1. 安裝 Docker 與 Docker Compose 插件。  
2. 配置 USB 讀取權限 (免 sudo)：  
   sudo usermod \-aG dialout $USER  
   \# 需登出重新登入或重啟系統生效

### **5.2 啟動雲端與後台服務 (Docker)**

1. 複製環境變數：cp .env.example .env 並填寫必要的金鑰。  
2. 啟動服務：  
   docker compose up \-d

3. 確認服務狀態：docker compose ps。前端介面可於 http://\<主機IP\>:3000 存取。

### **5.3 配置與啟動 Gateway 驅動 (Systemd)**

1. 進入 gateway-driver 目錄，編譯 Go 執行檔：  
   go build \-o esl-gateway

2. 將 esl-gateway.service 複製到系統目錄並啟動：  
   sudo cp esl-gateway.service /etc/systemd/system/  
   sudo systemctl daemon-reload  
   sudo systemctl enable \--now esl-gateway

3. 查看 Gateway 運行日誌：  
   sudo journalctl \-u esl-gateway \-f

## **6\. 技術選型總結**

* **作業系統**: Ubuntu Linux (Host) / Alpine Linux (Docker Containers)  
* **前端框架**: React.js  
* **前端伺服器**: Nginx  
* **後端 API**: Go (Golang)  
* **資料庫**: MySQL 8.0  
* **硬體驅動**: Go (Golang) \+ go.bug.st/serial 套件  
* **進程管理**: Docker Compose (後台) / systemd (閘道驅動)