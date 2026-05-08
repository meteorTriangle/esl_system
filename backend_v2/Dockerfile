# 階段一：編譯環境 (Builder)
FROM golang:1.25-alpine AS builder
WORKDIR /app

# 設定 Go Proxy 避免下載逾時 (如有需要)
ENV GOPROXY=https://goproxy.cn,direct

# 先複製 go.mod 與 go.sum 並下載依賴，善用 Docker 快取
COPY go.mod go.sum ./
RUN go mod download

# 複製程式碼並進行編譯 (關閉 CGO 以確保執行檔可以在純淨環境執行)
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o esl-backend cmd/api/main.go

# 階段二：正式執行環境 (最終的輕量 Image)
FROM alpine:latest
WORKDIR /root/

# 從編譯階段把執行檔複製過來
COPY --from=builder /app/esl-backend .

# 連結外部路徑 儲存日誌、字型、佈局配置、韌體檔案、ESL型號資料等
VOLUME ["/data/logs", "/data/fonts", "/data/layouts", "/data/firmware", "/data/esl_models"]

# 開放 API Port (假設您的 Go 程式是 listen 8080)
EXPOSE 8086

# 啟動 Go 伺服器
CMD ["./esl-backend"]
