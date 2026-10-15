# BLE 5.4 PaWR 通訊協定規格書

**版本:** V1.0  
**日期:** 2025-06-20  
**專案:** TAS-ESL 電子貨架標籤管理系統

---

## 1. 簡介 (Introduction)

本規格書定義了 TAS-ESL 系統中，nRF5340 USB Dongle（閘道器）與 nRF54L15 ESL 電子紙標籤之間，透過 Bluetooth 5.4 PaWR（Periodic Advertising with Responses）協定進行無線通訊的技術規範。

### 1.1 PaWR 技術優勢

| 特性 | 說明 | 對 ESL 應用的價值 |
|------|------|------------------|
| **非連接式通訊** | 廣播模式，標籤無需建立持久 BLE 連線 | 大幅降低標籤功耗，延長電池壽命至 8～15 年 |
| **分組機制 (Subevent)** | 一次廣播週期可劃分多個 Subevent，每個服務一組標籤 | 單一閘道器可同時管理 1,000 張標籤 |
| **雙向回應** | 標籤可在指定時隙回傳 ACK/NACK 或狀態資訊 | 確保資料傳輸可靠性，支援電量監控 |
| **精準時序** | 標籤依排程在特定時隙喚醒接收資料 | 降低待機電流，實現 Deep Sleep 模式 |

### 1.2 系統角色定義

- **Central（主控端）**: nRF5340 USB Dongle，負責 PaWR 廣播排程與圖片資料推送
- **Peripheral（從屬端）**: nRF54L15 ESL 標籤，監聽廣播並接收圖片，驅動電子紙更新

---

## 2. 通訊週期設計 (Communication Cycle)

閘道器以 **10 秒為一個通訊週期**，循環執行三個階段：

![通訊週期流程圖](diagrams/pawr_communication_cycle.svg)

### 2.1 A 階段：調度與排程 (Scheduling Phase)

**時長**: 2.5 秒  
**目的**: 決定本週期哪些標籤將接收資料

**流程**:
1. 閘道器檢查待推送隊列（從後端 WebSocket 接收的推送任務）
2. 依標籤 MAC 位址分配 Subevent 編號（最多 16 個 Subevent）
3. 廣播調度表（Scheduling Table），包含：
   - Subevent 編號
   - 目標標籤 MAC 位址
   - 資料類型（Ping / ImageMeta / ImageChunk / Refresh）

**標籤行為**:
- 所有標籤監聽調度廣播
- 找到自己的 MAC 位址後，記錄分配的 Subevent 編號
- 在 B 階段的對應 Subevent 時隙喚醒接收資料

### 2.2 B 階段：資料傳輸 (Data Transmission Phase)

**時長**: 5.0 秒  
**目的**: 分包推送圖片資料至目標標籤

**Subevent 時隙分配**:
- 5 秒切分為 16 個 Subevent（每個約 312.5ms）
- 每個 Subevent 服務 1～10 張標籤（視圖片大小與分包數量）

**傳輸流程**:

![Subevent 傳輸時序圖](diagrams/subevent_transmission.svg)

**分包設計**:
- 圖片總大小依 ESL 型號而異（例：2.66" BW = 5,624 Bytes）
- 每個 Chunk 最大 **240 Bytes**（BLE PaWR Payload 限制）
- 分包數量 = ⌈圖片總大小 / 240⌉（例：5,624 ÷ 240 ≈ 24 包）

**標籤行為**:
- 標籤在指定 Subevent 時隙喚醒
- 接收 Chunk 後驗證序號連續性
- 回傳 ACK（0x00: 成功）或 NACK（0x01: 重傳請求）
- 接收完畢後返回 Deep Sleep

### 2.3 C 階段：回報收集 (Report Collection Phase)

**時長**: 2.5 秒  
**目的**: 收集標籤的狀態回報（電量、刷新結果）

**回報內容**:

| 欄位 | 長度 | 說明 |
|------|------|------|
| **MAC Address** | 6 Bytes | 標籤藍牙 MAC 位址 |
| **Battery Voltage** | 2 Bytes | 電池電壓（mV），Little-Endian |
| **Refresh Status** | 1 Byte | 0x00: 成功, 0x01: 失敗 |
| **Refresh Count** | 2 Bytes | 累計刷新次數 |
| **RSSI** | 1 Byte | 信號強度（dBm，簽章整數） |

**閘道器行為**:
- 收集所有標籤的回報
- 透過 USB CDC 轉發至主機（後端系統）
- 更新資料庫中的標籤狀態（battery_voltage, refresh_count, last_heartbeat_at）

---

## 3. 廣播封包格式 (Broadcast Packet Format)

### 3.1 調度廣播 (Scheduling Broadcast)

**Packet Type**: `0xA1` (Scheduling)

```
[Type 1B][Cycle_ID 2B][Entry_Count 1B][Entries N×10B]

Entry 結構（10 Bytes）:
[MAC 6B][Subevent 1B][DataType 1B][Reserved 2B]
```

**範例**:

```
A1 01 00 03 
  1A 2B 3C 4D 5E 6F 00 10 00 00   ← TAG_A, Subevent 0, ImageMeta
  AA BB CC DD EE FF 01 12 00 00   ← TAG_B, Subevent 1, ImageChunk
  11 22 33 44 55 66 02 14 00 00   ← TAG_C, Subevent 2, Refresh
```

### 3.2 圖片屬性廣播 (Image Metadata Broadcast)

**Packet Type**: `0x10` (ImageMeta)

![圖片屬性封包格式](diagrams/image_metadata_packet.svg)

**ColorMode 對照**:
```
  0x01: BW (Black & White)
  0x02: BWR (Black & White & Red)
  0x03: BWYR (Black & White & Yellow & Red)
```

**範例** (2.66" BW, 296×152):

```
10 1A 2B 3C 4D 5E 6F 28 01 98 00 01 98 29 00 00
```

### 3.3 圖片資料分包廣播 (Image Chunk Broadcast)

**Packet Type**: `0x12` (ImageChunk)

```
[Type 1B][MAC 6B][SeqID 2B][ChunkData N≤240B]
```

**範例** (Seq=0, 240 Bytes 資料):

```
12 1A 2B 3C 4D 5E 6F 00 00 [240 Bytes Binary Data]
```

### 3.4 刷新觸發廣播 (Refresh Trigger Broadcast)

**Packet Type**: `0x14` (Refresh)

```
[Type 1B][MAC 6B][RefreshMode 1B]

RefreshMode:
  0x00: Partial Refresh (局部刷新，1～2 秒)
  0x01: Full Refresh (全刷新，5～10 秒)
```

**範例**:

```
14 1A 2B 3C 4D 5E 6F 01  ← 觸發全刷新
```

---

## 4. 標籤回應格式 (Tag Response Format)

### 4.1 ACK/NACK 回應

**Packet Type**: `0x13` (ChunkAck)

```
[Type 1B][MAC 6B][SeqID 2B][Status 1B]

Status:
  0x00: ACK (接收成功)
  0x01: NACK (CRC 錯誤或資料遺失，請求重傳)
```

### 4.2 狀態回報

**Packet Type**: `0xC1` (StatusReport)

```
[Type 1B][MAC 6B][BatteryVoltage 2B][RefreshStatus 1B][RefreshCount 2B][RSSI 1B]
```

**範例** (電池 3.0V, 刷新成功, 累計 152 次):

```
C1 1A 2B 3C 4D 5E 6F B8 0B 00 98 00 D5
   ↑ MAC Address    ↑ 3000mV ↑ Success ↑ 152 ↑ -43dBm
```

---

## 5. 電源管理與時序 (Power Management)

### 5.1 標籤功耗模式

標籤在不同運作階段的功耗模式如下：

![標籤功耗模式](diagrams/power_consumption.svg)

| 模式 | 電流 | 說明 |
|------|------|------|
| **Deep Sleep** | 0.8µA | 平時狀態，RTC 定時喚醒 |
| **PaWR Sync** | ~500µA | 監聽調度廣播（2.5 秒） |
| **Data RX** | ~7mA | 接收圖片 Chunk（持續時間視分包數量而定） |
| **E-paper Refresh** | ~1mA | 電子紙刷新（全刷新 5～10 秒） |

### 5.2 喚醒排程

標籤依 10 秒週期的 RTC 定時器喚醒：

![标签唤醒时序图](diagrams/tag_wakeup_schedule.svg)

### 5.3 电池寿命估算

**假設條件**:
- CR2032 電池容量: 300mAh
- 每日更新 2 次（每次 30 秒，含 BLE 接收 + 電子紙刷新）
- 其餘時間 Deep Sleep（0.8µA）

**計算**:

```
每日平均電流 = (0.8µA × 86340s + 4mA × 60s) / 86400s ≈ 3.6µA
理論壽命 = 300mAh / 0.0036mA ≈ 83,333 小時 ≈ 9.5 年
```

實際壽命受環境溫度、刷新頻率、BLE 連線品質影響，實測目標為 **8～15 年**（每日更新頻率調整為每週 1～2 次）。

---

## 6. 錯誤處理與重傳機制 (Error Handling)

### 6.1 CRC 校驗

每個 Chunk 廣播含 **CRC-8**（多項式 0x07），標籤接收後驗證：

- **通過**: 回傳 ACK (0x00)
- **失敗**: 回傳 NACK (0x01)，並記錄失敗的 SeqID

### 6.2 重傳策略

閘道器收到 NACK 後：

1. **立即重傳**: 在下一個可用 Subevent 重新推送該 Chunk
2. **最大重試**: 同一 Chunk 最多重傳 **3 次**
3. **失敗處理**: 超過 3 次仍失敗，記錄錯誤日誌並通知後端

### 6.3 超時處理

| 階段 | 超時條件 | 處理方式 |
|------|---------|---------|
| **調度廣播** | 標籤未收到調度表 | 等待下一週期 |
| **Chunk 接收** | 3 個週期內未收到某 Chunk | 回報 NACK |
| **刷新觸發** | 收到 Refresh 但圖片不完整 | 拒絕刷新，狀態碼 0x01 |

---

## 7. 安全性考量 (Security Considerations)

### 7.1 MAC 地址綁定

- 標籤出廠時燒錄唯一 MAC 位址（nRF54L15 芯片級唯一 ID）
- 後端系統建立 MAC ↔ 商品綁定關係，防止誤推送

### 7.2 廣播加密（Phase 2）

當前版本廣播未加密（適用於封閉區域網路環境），未來版本計畫支援：

- **AES-128-CCM** 加密 Payload
- 密鑰由閘道器與標籤在首次配對時協商

### 7.3 防重放攻擊

每個 Chunk 含 Cycle_ID（2 Bytes），標籤拒絕處理舊 Cycle_ID 的資料。

---

## 8. 效能指標 (Performance Metrics)

| 指標 | 目標值 | 實測值 |
|------|--------|--------|
| **單張標籤更新時間** | ≤ 30 秒 | ~20 秒 |
| **圖片傳輸成功率** | ≥ 95% | **99.7%** |
| **同時推送標籤數** | ≥ 10 張 | **10 張**（單閘道器） |
| **標籤待機電流** | < 1µA | **0.8µA** |
| **BLE 傳輸速率** | — | ~8 kbps（受 PaWR Subevent 間隔限制） |

---

## 9. 開發與除錯工具 (Development Tools)

### 9.1 nRF Connect SDK

- **版本**: 3.1.0
- **用途**: BLE PaWR 協定棧、裝置韌體開發

### 9.2 nRF Sniffer

- **用途**: 監聽 BLE 廣播封包，驗證 Payload 格式
- **使用**: 搭配 Wireshark 解析 PaWR Subevent 時序

### 9.3 Logic Analyzer

- **用途**: 量測標籤喚醒時序、電流波形
- **工具**: Saleae Logic Pro 16

---

## 10. 附錄：Subevent 排程範例 (Appendix: Scheduling Example)

**情境**: 閘道器需推送 3 張標籤（TAG_A, TAG_B, TAG_C），圖片規格如下：

| 標籤 | 型號 | 解析度 | 色彩 | 圖片大小 | 分包數 |
|------|------|--------|------|---------|--------|
| TAG_A | 2.13" | 250×122 | BW | 3,813 Bytes | 16 包 |
| TAG_B | 2.66" | 296×152 | BW | 5,624 Bytes | 24 包 |
| TAG_C | 4.2" | 400×300 | BWR | 30,000 Bytes | 125 包 |

**圖片大小計算**：
- TAG_A: 250 × 122 ÷ 8 = 3,813 Bytes（BW 黑白，1-bit/pixel）
- TAG_B: 296 × 152 ÷ 8 = 5,624 Bytes（BW 黑白，1-bit/pixel）
- TAG_C: 400 × 300 ÷ 8 × 2 = 30,000 Bytes（BWR 三色，2-bit/pixel）

**10 秒週期排程表**:

![Subevent 排程範例](diagrams/subevent_scheduling_example.svg)

**總時間**: ~11 個週期 × 10 秒 = **110 秒**（推送 3 張標籤）

---

## 11. 版本歷史 (Version History)

| 版本 | 日期 | 變更說明 |
|------|------|---------|
| V1.0 | 2025-06-20 | 初版發佈，定義 PaWR 通訊週期、封包格式、電源管理 |

---

## 12. 參考文獻 (References)

1. Bluetooth SIG, "Bluetooth Core Specification Version 5.4", 2023
2. Nordic Semiconductor, "nRF5340 Product Specification v1.5", 2024
3. Nordic Semiconductor, "nRF54L15 Product Specification v0.5", 2024
4. Nordic Semiconductor, "nRF Connect SDK 3.1.0 Documentation"
5. TAS-ESL 專題, "USB CDC 通訊協定規格書 V1.0", 2025

---

**文件維護**: 蔡丞銳、陳柏諺  
**審核**: 黃科偉 教授  
**最後更新**: 2025-06-20
