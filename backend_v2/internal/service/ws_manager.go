package service

import (
	"fmt"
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
	id   string
	conn *websocket.Conn
	mu   sync.Mutex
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
	m.mu.Lock()
	m.conns[gatewayID] = &gatewayConn{id: gatewayID, conn: conn}
	m.mu.Unlock()
	now := time.Now()
	_ = m.gatewayRepo.UpdateStatus(gatewayID, "online", &now)
	m.broadcast(GatewayStatusEvent{GatewayID: gatewayID, Status: "online", Timestamp: now})
}

// Unregister 移除連線並將 Gateway 狀態更新為 offline
func (m *WSManager) Unregister(gatewayID string) {
	m.mu.Lock()
	delete(m.conns, gatewayID)
	m.mu.Unlock()
	now := time.Now()
	_ = m.gatewayRepo.UpdateStatus(gatewayID, "offline", &now)
	m.broadcast(GatewayStatusEvent{GatewayID: gatewayID, Status: "offline", Timestamp: now})
}

// Send 向指定 Gateway 發送二進位訊息
func (m *WSManager) Send(gatewayID string, data []byte) error {
	m.mu.RLock()
	c, ok := m.conns[gatewayID]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("gateway %s not connected", gatewayID)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conn.WriteMessage(websocket.BinaryMessage, data)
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
