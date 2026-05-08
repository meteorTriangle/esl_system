這是一份為您整理的標準通訊規格書。您可以直接將此內容複製到 Word、Markdown 編輯器或公司的內部 Wiki（如 Confluence）中做為正式的開發文件。
# USB 轉藍牙電子紙閘道器通訊規格書
**版本:** V1.0
**日期:** 2026-04-17
## 1. 簡介 (Introduction)
本規格書定義了上位機（Host PC/System）透過 USB Virtual COM 介面，與 USB 閘道器（Gateway/Dongle）進行通訊的協定。閘道器負責將接收到的指令與圖片資料，根據目標的 MAC 位址，透過藍牙轉發至對應的電子紙裝置並進行畫面更新。
## 2. 實體層參數 (Physical Layer Parameters)
USB 虛擬序列埠 (Virtual COM Port) 的底層 UART 通訊參數設定如下：
 * **Baud Rate (傳輸速率):** 115200 bps (可依硬體條件向上支援至 921600 bps)
 * **Data Bits (資料位元):** 8 bits
 * **Parity (同位檢查):** None
 * **Stop Bits (停止位元):** 1 bit
 * **Flow Control (流量控制):** None
 * **位元組順序 (Byte Order):** 多位元組資料（如 Length, CRC, Width, Height）皆採用 **Little-Endian (低位元組在前)** 格式傳輸。
## 3. 封包結構 (Frame Structure)
所有上位機至閘道器 (TX)，以及閘道器回傳至上位機 (RX) 的通訊，皆須遵循以下統一封包結構。
| 偏移量 (Offset) | 欄位名稱 (Field) | 長度 (Bytes) | 說明 (Description) |
|---|---|---|---|
| 0 | **Header 0** | 1 | 封包起始特徵碼 0，固定為 0xAA |
| 1 | **Header 1** | 1 | 封包起始特徵碼 1，固定為 0x55 |
| 2-7 | **MAC Address** | 6 | 目標裝置藍牙 MAC 位址 (如 1A:2B:3C:4D:5E:6F) |
| 8 | **Command** | 1 | 指令碼 (詳見第 4 節) |
| 9-10 | **Length** | 2 | Payload 的長度 (N)，Little-Endian |
| 11 | **Payload** | N | 實際指令資料內容，長度由 Length 決定 (0~256 bytes) |
| 11+N | **CRC-16 LSB** | 1 | CRC-16 校驗碼低位元組 |
| 12+N | **CRC-16 MSB** | 1 | CRC-16 校驗碼高位元組 |
> **備註 (CRC-16 計算方式):**
>  * 多項式 (Polynomial): 0x1021 (CRC-16/CCITT-FALSE 或依韌體實作定義)
>  * 計算範圍: 從 **MAC Address** 的第 1 個 byte 開始，直到 **Payload** 的最後 1 個 byte 結束。不包含 Header 與 CRC 本身。
> 
## 4. 指令集定義 (Command Dictionary)
主機發送指令為偶數 (Even)，裝置回傳確認 (ACK) 為奇數 (Odd)。
### 4.1 裝置搜尋與連線 (Device Ping)
用於確認目標 MAC 位址的裝置是否在連線範圍內且狀態就緒。
 * **主機發送: 尋找裝置 CMD: 0x01**
   * Length: 0x0000
   * Payload: 無
 * **裝置回傳: 尋找回覆 CMD: 0x02**
   * Length: 0x0001
   * Payload: 狀態碼 (1 Byte)
     * 0x00: 裝置就緒 (Ready)
     * 0x01: 裝置離線/找不到 (Offline)
     * 0x02: 裝置忙碌中 (Busy)
### 4.2 圖片傳輸控制 (Image Metadata)
開始傳送圖片前，主機需先發送圖片的屬性與總資料量，讓裝置配置緩衝區。
 * **主機發送: 開始傳輸 CMD: 0x10**
   * Length: 0x0009
   * Payload: (9 Bytes)
     * Byte 0-1: 圖片寬度 (Width)，Little-Endian
     * Byte 2-3: 圖片高度 (Height)，Little-Endian
     * Byte 4: 顏色模式 (0x01: 單色黑白, 0x02: 黑白紅三色)
     * Byte 5-8: 圖片總位元組數 (Total Image Bytes)，Little-Endian
 * **裝置回傳: 傳輸允許回覆 CMD: 0x11**
   * Length: 0x0001
   * Payload: 狀態碼 (1 Byte)
     * 0x00: 允許傳輸 (ACK, 緩衝區配置成功)
     * 0x01: 拒絕傳輸 (NACK, 記憶體不足或參數錯誤)
### 4.3 圖片資料分包 (Image Data Chunk)
圖片資料需切分為多個 Chunk 依序發送，每個 Chunk 最大建議不超過 256 Bytes。
 * **主機發送: 傳送分包 CMD: 0x12**
   * Length: 0x0002 + Chunk_Size
   * Payload:
     * Byte 0-1: 分包序號 (Packet Sequence ID)，從 0x0000 開始遞增。
     * Byte 2-N: 圖片二進位資料 (Image Data)。
 * **裝置回傳: 接收確認 CMD: 0x13**
   * Length: 0x0003
   * Payload: (3 Bytes)
     * Byte 0-1: 回覆的封包序號 (Sequence ID)
     * Byte 2: 狀態碼
       * 0x00: 接收成功 (ACK)
       * 0x01: 檢查碼錯誤 / 資料遺失，請求重傳 (NACK)
### 4.4 畫面更新 (Refresh Trigger)
當圖片總位元組數傳送完畢後，主機發出更新指令驅動電子紙。
 * **主機發送: 觸發更新 CMD: 0x14**
   * Length: 0x0001
   * Payload: 刷新模式 (1 Byte)
     * 0x00: 區域刷新 (Partial Refresh - 若面板支援)
     * 0x01: 全局刷新 (Full Refresh)
 * **裝置回傳: 更新回覆 CMD: 0x15**
   * Length: 0x0001
   * Payload: 狀態碼 (1 Byte)
     * 0x00: 成功接收並開始刷新 (ACK)
     * 0x01: 失敗，資料不完整 (NACK)
### 4.5 裝置斷線 (Disconnect)
主機主動要求閘道器斷開與目標裝置的藍牙連線。
 * **主機發送: 斷線指令 CMD: 0x20**
   * Length: 0x0000
   * Payload: 無
 * **裝置回傳: 斷線回覆 CMD: 0x21**
   * Length: 0x0001
   * Payload: 狀態碼 (1 Byte)
     * 0x00: 斷線成功 (ACK)
     * 0x01: 裝置未連線 (Offline)

## 5. 標準通訊流程與超時機制 (Workflow & Timeout)
 1. **Ping 階段 (Timeout: 2000ms):**
   主機發送 0x01，若 2000ms 內未收到 0x02 回覆，則視為裝置離線，結束流程。
 2. **Metadata 階段 (Timeout: 1000ms):**
   主機發送 0x10，若收到允許 (0x00) 則進入下一步；若超時或收到拒絕，則結束流程。
 3. **Data 傳輸階段 (Timeout: 1000ms / Chunk):**
   主機發送 Seq=0 的 0x12 封包，等待 0x13 回覆。
   * 若收到 0x00 (成功): 序號 +1，發送下一個 Chunk。
   * 若收到 0x01 (要求重傳) 或發生 **Timeout**: 主機應重新發送同一個序號的 Chunk。單一 Chunk 最大重傳次數為 **3 次**，超過則宣告傳輸失敗。
 4. **Refresh 階段 (Timeout: 1000ms):**
   主機發送 0x14，等待 0x15 回覆 0x00。此時閘道器可中斷與主機的高頻對話，由閘道器與電子紙自行完成物理刷新。
