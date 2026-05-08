package service

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"esl-backend/internal/config"
	"esl-backend/internal/models"
	"esl-backend/internal/repository/mysql"

	"github.com/gorilla/websocket"
)

const (
	maxChunkPayload = 242 // 與 example/epdgw/epdgw.go 的 MaxChunkPayload 一致
	maxRetries      = 3
)

type GatewayConnection struct {
	GatewayID string
	Conn      *websocket.Conn
	mu        sync.Mutex
	AckChan   chan []byte
	rxBuf     []byte     // 串流接收緩衝區，用來組合碎片封包
	rxMu      sync.Mutex // 保護 rxBuf
}

// SSE 狀態事件
type GatewayStatusEvent struct {
	GatewayID string `json:"gateway_id"`
	Status    string `json:"status"`
}

var (
	gatewayConns = make(map[string]*GatewayConnection)
	mu           sync.RWMutex

	// SSE subscribers
	sseSubscribers   = make(map[chan GatewayStatusEvent]struct{})
	sseMu            sync.RWMutex
)

// SubscribeStatusEvents 訂閱 gateway 狀態事件（SSE 使用）
func SubscribeStatusEvents() chan GatewayStatusEvent {
	ch := make(chan GatewayStatusEvent, 10)
	sseMu.Lock()
	sseSubscribers[ch] = struct{}{}
	sseMu.Unlock()
	return ch
}

// UnsubscribeStatusEvents 取消訂閱
func UnsubscribeStatusEvents(ch chan GatewayStatusEvent) {
	sseMu.Lock()
	delete(sseSubscribers, ch)
	sseMu.Unlock()
	close(ch)
}

// broadcastStatus 廣播狀態變更給所有 SSE 訂閱者
func broadcastStatus(gatewayID, status string) {
	evt := GatewayStatusEvent{GatewayID: gatewayID, Status: status}
	sseMu.RLock()
	for ch := range sseSubscribers {
		select {
		case ch <- evt:
		default:
		}
	}
	sseMu.RUnlock()
}

// AddConnection 將網關加入連線池
func AddConnection(gatewayID string, conn *websocket.Conn) *GatewayConnection {
	client := &GatewayConnection{
		GatewayID: gatewayID,
		Conn:      conn,
		AckChan:   make(chan []byte, 100),
	}

	mu.Lock()
	gatewayConns[gatewayID] = client
	mu.Unlock()

	config.DB.Model(&models.Gateway{}).Where("id = ?", gatewayID).Updates(map[string]interface{}{
		"status":       "online",
		"last_seen_at": time.Now(),
	})

	broadcastStatus(gatewayID, "online")
	log.Printf("Gateway %s connected & status updated to online", gatewayID)
	return client
}

// RemoveConnection 移除網關連線
func RemoveConnection(gatewayID string) {
	mu.Lock()
	if client, exists := gatewayConns[gatewayID]; exists {
		close(client.AckChan)
		delete(gatewayConns, gatewayID)
	}
	mu.Unlock()

	config.DB.Model(&models.Gateway{}).Where("id = ?", gatewayID).Updates(map[string]interface{}{
		"status": "offline",
	})
	broadcastStatus(gatewayID, "offline")
	log.Printf("Gateway %s disconnected", gatewayID)
}

// HandleIncomingMessage 處理接收到的資料：串流累積並解析完整封包後推送至 AckChan
func HandleIncomingMessage(gatewayID string, data []byte) {
	mu.RLock()
	client, exists := gatewayConns[gatewayID]
	mu.RUnlock()
	if !exists {
		return
	}

	client.rxMu.Lock()
	client.rxBuf = append(client.rxBuf, data...)
	for {
		frame, remaining, ok := parseFrame(client.rxBuf)
		if !ok {
			break
		}
		client.rxBuf = remaining
		select {
		case client.AckChan <- frame:
		default:
			log.Printf("Gateway %s AckChan is full, dropping frame", gatewayID)
		}
	}
	client.rxMu.Unlock()
}

// parseFrame 解析串流資料，回傳 [cmd(1)+payload, remaining, ok]
// 回傳的 parsed 格式：[cmd byte | payload bytes]
func parseFrame(data []byte) ([]byte, []byte, bool) {
	for len(data) >= 2 {
		if data[0] == 0xAA && data[1] == 0x55 {
			break
		}
		data = data[1:]
	}
	// 最小封包 = 2(header) + 6(mac) + 1(cmd) + 2(len) + 0(payload) + 2(crc) = 13
	if len(data) < 13 {
		return nil, data, false
	}
	payloadLen := int(binary.LittleEndian.Uint16(data[9:11]))
	totalLen := 13 + payloadLen
	if len(data) < totalLen {
		return nil, data, false
	}
	// 驗證 CRC（與 example buildFrame 一致：crc 計算範圍為 frame[2:11+payloadLen]）
	calcCRC := calculateCRC16(data[2 : 11+payloadLen])
	rxCRC := binary.LittleEndian.Uint16(data[11+payloadLen : 13+payloadLen])
	if calcCRC != rxCRC {
		// CRC 錯誤，跳過這個 byte 重試
		return parseFrame(data[1:])
	}
	cmd := data[8]
	var payload []byte
	if payloadLen > 0 {
		payload = make([]byte, payloadLen)
		copy(payload, data[11:11+payloadLen])
	}
	// 回傳 [cmd | payload] 便於 sendWithAck 識別
	result := append([]byte{cmd}, payload...)
	return result, data[totalLen:], true
}

// parseMACBytes 將 "AA:BB:CC:DD:EE:FF" 字串轉為 6 bytes
func parseMACBytes(mac string) [6]byte {
	var out [6]byte
	parts := strings.Split(mac, ":")
	for i, p := range parts {
		if i >= 6 {
			break
		}
		b, _ := hex.DecodeString(p)
		if len(b) > 0 {
			out[i] = b[0]
		}
	}
	return out
}

// buildFrame 建立符合協定的二進位封包（與 example/epdgw/epdgw.go buildFrame 邏輯一致）
// Frame: AA 55 | MAC(6) | CMD(1) | LEN_LO LEN_HI | PAYLOAD(N) | CRC_LO CRC_HI
// CRC 計算範圍：MAC 開始到 PAYLOAD 結束（不含 Header 和 CRC 本身）
func buildFrame(mac string, cmd byte, payload []byte) []byte {
	macBytes := parseMACBytes(mac)
	pLen := len(payload)
	frame := make([]byte, 0, 13+pLen)
	frame = append(frame, 0xAA, 0x55)
	frame = append(frame, macBytes[:]...)
	frame = append(frame, cmd)
	frame = append(frame, byte(pLen&0xFF), byte(pLen>>8))
	frame = append(frame, payload...)
	crc := calculateCRC16(frame[2:]) // frame[2:] = MAC + CMD + LEN + PAYLOAD
	frame = append(frame, byte(crc&0xFF), byte(crc>>8))
	return frame
}

func calculateCRC16(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if (crc & 0x8000) != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc = crc << 1
			}
		}
	}
	return crc
}

// sendWithAck 傳送二進位封包並等待指定 ACK，parsed 格式為 [cmd | payload...]
func sendWithAck(client *GatewayConnection, frame []byte, expectedCmd byte, timeout time.Duration) error {
	client.mu.Lock()
	err := client.Conn.WriteMessage(websocket.BinaryMessage, frame)
	client.mu.Unlock()
	if err != nil {
		return err
	}

	timer := time.After(timeout)
	for {
		select {
		case parsed := <-client.AckChan:
			if len(parsed) == 0 || parsed[0] != expectedCmd {
				continue // 忽略非目標 ACK
			}
			payload := parsed[1:]
			var status byte = 0x00
			switch expectedCmd {
			case 0x13: // CmdDataChunkRsp: payload = [seqLo, seqHi, status]
				if len(payload) >= 3 {
					status = payload[2]
				}
			default: // 其他 ACK: payload[0] = status
				if len(payload) >= 1 {
					status = payload[0]
				}
			}
			if status != 0x00 {
				return fmt.Errorf("NACK status=0x%02X", status)
			}
			return nil
		case <-timer:
			return errors.New("timeout waiting for ACK")
		}
	}
}

// SendRefreshCommandToTag 依照協定完成標籤刷新（與 example/epdgw/epdgw.go 流程一致）
func SendRefreshCommandToTag(tagMAC string, width int, height int, colorMode byte, base64ImageData string) error {
	tag, err := mysql.GetTagByMAC(tagMAC)
	if err != nil {
		return err
	}

	mu.RLock()
	client, exists := gatewayConns[tag.GatewayID]
	mu.RUnlock()

	if !exists {
		return errors.New("gateway is offline")
	}

	imgData, err := base64.StdEncoding.DecodeString(base64ImageData)
	if err != nil {
		return errors.New("invalid base64 image data")
	}

	log.Printf("[ESL] Starting update for MAC: %s (%dx%d color=%d size=%d bytes)",
		tagMAC, width, height, colorMode, len(imgData))

	// 1. Ping（Timeout 8s，裝置可能需要 BLE 連線時間）
	pingFrame := buildFrame(tagMAC, 0x01, nil)
	if err := sendWithAck(client, pingFrame, 0x02, 8*time.Second); err != nil {
		return fmt.Errorf("ping: %w", err)
	}
	log.Printf("[ESL] %s ping OK", tagMAC)

	// 2. Image Metadata（Timeout 10s）
	metaPayload := make([]byte, 9)
	binary.LittleEndian.PutUint16(metaPayload[0:2], uint16(width))
	binary.LittleEndian.PutUint16(metaPayload[2:4], uint16(height))
	metaPayload[4] = colorMode
	binary.LittleEndian.PutUint32(metaPayload[5:9], uint32(len(imgData)))

	metaFrame := buildFrame(tagMAC, 0x10, metaPayload)
	if err := sendWithAck(client, metaFrame, 0x11, 10*time.Second); err != nil {
		return fmt.Errorf("image meta: %w", err)
	}
	log.Printf("[ESL] %s meta OK", tagMAC)

	// 3. Image Data Chunks（每 Chunk 最大 242 bytes，最多重試 3 次，Timeout 2s）
	totalChunks := (len(imgData) + maxChunkPayload - 1) / maxChunkPayload
	for seq := 0; seq < totalChunks; seq++ {
		start := seq * maxChunkPayload
		end := start + maxChunkPayload
		if end > len(imgData) {
			end = len(imgData)
		}
		chunkPayload := make([]byte, 2+end-start)
		binary.LittleEndian.PutUint16(chunkPayload[0:2], uint16(seq))
		copy(chunkPayload[2:], imgData[start:end])

		chunkFrame := buildFrame(tagMAC, 0x12, chunkPayload)
		success := false
		for retry := 0; retry < maxRetries; retry++ {
			if sendWithAck(client, chunkFrame, 0x13, 2*time.Second) == nil {
				success = true
				break
			}
			log.Printf("[ESL] %s chunk %d/%d retry %d", tagMAC, seq+1, totalChunks, retry+1)
		}
		if !success {
			return fmt.Errorf("chunk %d failed after %d retries", seq, maxRetries)
		}
	}
	log.Printf("[ESL] %s all %d chunks sent", tagMAC, totalChunks)

	// 4. Refresh（Timeout 15s，BLE 傳輸 + 電子紙刷新）
	refreshFrame := buildFrame(tagMAC, 0x14, []byte{0x01})
	if err := sendWithAck(client, refreshFrame, 0x15, 15*time.Second); err != nil {
		return fmt.Errorf("refresh: %w", err)
	}
	log.Printf("[ESL] %s refresh triggered", tagMAC)

	// 5. Disconnect
	disconFrame := buildFrame(tagMAC, 0x20, nil)
	// Disconnect 失敗不算致命錯誤（裝置可能已自行斷線）
	if err := sendWithAck(client, disconFrame, 0x21, 2*time.Second); err != nil {
		log.Printf("[ESL] %s disconnect: %v (ignored)", tagMAC, err)
	}

	log.Printf("[ESL] %s updated successfully", tagMAC)
	tag.SyncStatus = "synced"
	now := time.Now()
	tag.LastRefreshAt = &now
	mysql.UpdateTag(tag)

	return nil
}
