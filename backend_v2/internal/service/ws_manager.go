package service

import (
	"encoding/binary"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"esl_backend/internal/repository"
)

// GatewayStatusEvent 用於 SSE 推播給前端
type GatewayStatusEvent struct {
	GatewayID string    `json:"gateway_id"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

type gatewayConn struct {
	id      string
	conn    *websocket.Conn
	mu      sync.Mutex
	AckChan chan []byte // parsed frames: [cmd | payload...]
	rxBuf   []byte     // stream reassembly buffer
	rxMu    sync.Mutex
}

// WSManager 管理所有 Gateway 的 WebSocket 連線與 SSE 廣播
type WSManager struct {
	conns       map[string]*gatewayConn
	mu          sync.RWMutex
	sseChans    map[chan GatewayStatusEvent]struct{}
	sseMu       sync.RWMutex
	gatewayRepo repository.GatewayRepository
}

func NewWSManager(gatewayRepo repository.GatewayRepository) *WSManager {
	return &WSManager{
		conns:       make(map[string]*gatewayConn),
		sseChans:    make(map[chan GatewayStatusEvent]struct{}),
		gatewayRepo: gatewayRepo,
	}
}

// Register 登記新的 WebSocket 連線，並將 Gateway 狀態更新為 online
func (m *WSManager) Register(gatewayID string, conn *websocket.Conn) {
	gc := &gatewayConn{
		id:      gatewayID,
		conn:    conn,
		AckChan: make(chan []byte, 100),
	}
	m.mu.Lock()
	m.conns[gatewayID] = gc
	m.mu.Unlock()
	now := time.Now()
	_ = m.gatewayRepo.UpdateStatus(gatewayID, "online", &now)
	m.broadcast(GatewayStatusEvent{GatewayID: gatewayID, Status: "online", Timestamp: now})
}

// Unregister 移除連線並將 Gateway 狀態更新為 offline
func (m *WSManager) Unregister(gatewayID string) {
	m.mu.Lock()
	if gc, ok := m.conns[gatewayID]; ok {
		close(gc.AckChan)
		delete(m.conns, gatewayID)
	}
	m.mu.Unlock()
	now := time.Now()
	_ = m.gatewayRepo.UpdateStatus(gatewayID, "offline", &now)
	m.broadcast(GatewayStatusEvent{GatewayID: gatewayID, Status: "offline", Timestamp: now})
}

// HandleIncoming 接收 Gateway 傳來的串流資料，累積後解析完整封包並推入 AckChan
func (m *WSManager) HandleIncoming(gatewayID string, data []byte) {
	m.mu.RLock()
	gc, ok := m.conns[gatewayID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	gc.rxMu.Lock()
	defer gc.rxMu.Unlock()
	gc.rxBuf = append(gc.rxBuf, data...)
	for {
		frame, remaining, ok := parseFrame(gc.rxBuf)
		if !ok {
			break
		}
		gc.rxBuf = remaining
		select {
		case gc.AckChan <- frame:
		default:
			log.Printf("[WS] gateway %s AckChan full, dropping frame", gatewayID)
		}
	}
}

// Send 向指定 Gateway 發送二進位訊息
func (m *WSManager) Send(gatewayID string, data []byte) error {
	m.mu.RLock()
	gc, ok := m.conns[gatewayID]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("gateway %s not connected", gatewayID)
	}
	gc.mu.Lock()
	defer gc.mu.Unlock()
	return gc.conn.WriteMessage(websocket.BinaryMessage, data)
}

// SendWithAck 傳送封包並等待指定 ACK cmd，與 V1 sendWithAck 邏輯一致
func (m *WSManager) SendWithAck(gatewayID string, frame []byte, expectedCmd byte, timeout time.Duration) error {
	m.mu.RLock()
	gc, ok := m.conns[gatewayID]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("gateway %s not connected", gatewayID)
	}
	gc.mu.Lock()
	err := gc.conn.WriteMessage(websocket.BinaryMessage, frame)
	gc.mu.Unlock()
	if err != nil {
		return err
	}
	timer := time.After(timeout)
	for {
		select {
		case parsed, open := <-gc.AckChan:
			if !open {
				return fmt.Errorf("gateway %s disconnected", gatewayID)
			}
			if len(parsed) == 0 || parsed[0] != expectedCmd {
				continue
			}
			payload := parsed[1:]
			var status byte
			switch expectedCmd {
			case 0x13: // CmdDataChunkRsp: [seqLo, seqHi, status]
				if len(payload) >= 3 {
					status = payload[2]
				}
			default:
				if len(payload) >= 1 {
					status = payload[0]
				}
			}
			if status != 0x00 {
				return fmt.Errorf("NACK status=0x%02X", status)
			}
			return nil
		case <-timer:
			return fmt.Errorf("timeout waiting for ACK 0x%02X", expectedCmd)
		}
	}
}

// IsConnected 回傳 Gateway 是否已連線
func (m *WSManager) IsConnected(gatewayID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.conns[gatewayID]
	return ok
}

// Subscribe 建立一個 SSE 事件通道
func (m *WSManager) Subscribe() chan GatewayStatusEvent {
	ch := make(chan GatewayStatusEvent, 16)
	m.sseMu.Lock()
	m.sseChans[ch] = struct{}{}
	m.sseMu.Unlock()
	return ch
}

// Unsubscribe 移除 SSE 事件通道
func (m *WSManager) Unsubscribe(ch chan GatewayStatusEvent) {
	m.sseMu.Lock()
	delete(m.sseChans, ch)
	m.sseMu.Unlock()
}

func (m *WSManager) broadcast(ev GatewayStatusEvent) {
	m.sseMu.RLock()
	defer m.sseMu.RUnlock()
	for ch := range m.sseChans {
		select {
		case ch <- ev:
		default:
		}
	}
}

// ── Frame parser (identical to V1 parseFrame) ─────────────────────────────────

// parseFrame 解析串流 buffer，回傳 [cmd|payload], remaining, ok
// 最小封包 = 2(header)+6(mac)+1(cmd)+2(len)+0(payload)+2(crc) = 13 bytes
func parseFrame(data []byte) ([]byte, []byte, bool) {
	for len(data) >= 2 {
		if data[0] == 0xAA && data[1] == 0x55 {
			break
		}
		data = data[1:]
	}
	if len(data) < 13 {
		return nil, data, false
	}
	payloadLen := int(binary.LittleEndian.Uint16(data[9:11]))
	totalLen := 13 + payloadLen
	if len(data) < totalLen {
		return nil, data, false
	}
	calcCRC := crc16Frame(data[2 : 11+payloadLen])
	rxCRC := binary.LittleEndian.Uint16(data[11+payloadLen : 13+payloadLen])
	if calcCRC != rxCRC {
		return parseFrame(data[1:]) // skip byte and retry
	}
	cmd := data[8]
	var payload []byte
	if payloadLen > 0 {
		payload = make([]byte, payloadLen)
		copy(payload, data[11:11+payloadLen])
	}
	return append([]byte{cmd}, payload...), data[totalLen:], true
}

// crc16Frame is the CRC-16/CCITT-FALSE used for frame validation
func crc16Frame(data []byte) uint16 {
	crc := uint16(0xFFFF)
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
