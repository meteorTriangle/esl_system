# 階段一：編譯環境 (Builder)
FROM node:18-alpine AS builder
WORKDIR /app

# 安裝依賴並進行打包 (Build)
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build
# (備註：如果是用 Vite 開發，打包指令可能是 npm run build，輸出資料夾通常是 dist/ )

# 階段二：正式執行環境 (使用 Nginx 伺服器)
FROM nginx:alpine

# 將打包好的靜態檔案複製到 Nginx 的預設網頁目錄 (針對 Vite 為 /app/dist)
COPY --from=builder /app/dist /usr/share/nginx/html

# 開放 Web Port
EXPOSE 80

# 啟動 Nginx
CMD ["nginx", "-g", "daemon off;"]
