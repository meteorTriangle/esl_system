package service

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"strconv"
	"time"

	"esl_backend/internal/models"
	"esl_backend/internal/repository"
)

const (
	dispatchInterval = 3 * time.Second // polling interval
	maxChunkPayload  = 242             // matches V1 maxChunkPayload
	maxChunkRetries  = 3               // retries per chunk on NACK
)

// TagDispatcher 是一個背景 goroutine，持續將 sync_status='pending' 的 Tag
// 渲染為 ESL 二進位格式，並透過 WebSocket 傳送給對應的 Gateway。
type TagDispatcher struct {
	tagRepo     repository.TagRepository
	productRepo repository.ProductRepository
	layoutSvc   *LayoutService
	wsManager   *WSManager
}

func NewTagDispatcher(
	tagRepo repository.TagRepository,
	productRepo repository.ProductRepository,
	layoutSvc *LayoutService,
	wsManager *WSManager,
) *TagDispatcher {
	return &TagDispatcher{
		tagRepo:     tagRepo,
		productRepo: productRepo,
		layoutSvc:   layoutSvc,
		wsManager:   wsManager,
	}
}

// Start 在背景啟動 dispatcher；ctx 取消時自動停止。
func (d *TagDispatcher) Start(ctx context.Context) {
	log.Println("[TagDispatcher] started")
	ticker := time.NewTicker(dispatchInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Println("[TagDispatcher] stopped")
			return
		case <-ticker.C:
			d.processPending()
		}
	}
}

func (d *TagDispatcher) processPending() {
	tags, err := d.tagRepo.GetPendingTags()
	if err != nil {
		log.Printf("[TagDispatcher] GetPendingTags error: %v", err)
		return
	}
	for _, tag := range tags {
		tag := tag // capture
		go d.dispatch(tag)
	}
}

func (d *TagDispatcher) dispatch(tag models.Tag) {
	mac := tag.MacAddress
	logPfx := fmt.Sprintf("[TagDispatcher][%s]", mac)

	// 確認 Gateway 已連線
	if !d.wsManager.IsConnected(tag.GatewayID) {
		log.Printf("%s gateway %s not connected, skipping", logPfx, tag.GatewayID)
		return
	}

	// 標記為 syncing，避免重複派送
	if err := d.tagRepo.UpdateSyncStatus(mac, "syncing"); err != nil {
		log.Printf("%s UpdateSyncStatus(syncing) error: %v", logPfx, err)
		return
	}

	// 取得商品資料
	data := map[string]string{}
	if tag.ProductID != nil && *tag.ProductID != "" {
		id, err := strconv.Atoi(*tag.ProductID)
		if err == nil {
			if p, err := d.productRepo.GetByID(id); err == nil {
				data["product_name"] = p.Name
				data["product_price"] = fmt.Sprintf("%.2f", p.Price)
				data["product_original_price"] = fmt.Sprintf("%.2f", p.OriginalPrice)
				data["product_barcode"] = p.Barcode
				data["product_stock_status"] = p.StockStatus
				data["product_description"] = p.Description
			}
		}
	}

	// 渲染 ESL binary
	eslBin, colorMode, width, height, err := d.layoutSvc.RenderESL(tag.TemplateID, data)
	if err != nil {
		log.Printf("%s RenderESL error: %v", logPfx, err)
		_ = d.tagRepo.UpdateSyncStatus(mac, "error")
		return
	}

	// 解析 MAC
	macBytes, err := parseMACBytes(mac)
	if err != nil {
		log.Printf("%s invalid MAC: %v", logPfx, err)
		_ = d.tagRepo.UpdateSyncStatus(mac, "error")
		return
	}

	// ── 1. Ping (CMD 0x01) → ACK 0x02 (timeout 8s, BLE connect time) ────────
	if err := d.wsManager.SendWithAck(tag.GatewayID,
		buildFrame(macBytes, 0x01, nil), 0x02, 8*time.Second); err != nil {
		log.Printf("%s ping failed: %v", logPfx, err)
		_ = d.tagRepo.UpdateSyncStatus(mac, "error")
		return
	}
	log.Printf("%s ping OK", logPfx)

	// ── 2. Image Metadata (CMD 0x10) → ACK 0x11 (timeout 10s) ───────────────
	// After Rotate90CW: physical width = logical height, physical height = logical width
	colorByte := byte(0x01)
	if colorMode == "BWR" {
		colorByte = 0x02
	}
	meta := make([]byte, 9)
	binary.LittleEndian.PutUint16(meta[0:2], uint16(height)) // physical width
	binary.LittleEndian.PutUint16(meta[2:4], uint16(width))  // physical height
	meta[4] = colorByte
	binary.LittleEndian.PutUint32(meta[5:9], uint32(len(eslBin)))
	if err := d.wsManager.SendWithAck(tag.GatewayID,
		buildFrame(macBytes, 0x10, meta), 0x11, 10*time.Second); err != nil {
		log.Printf("%s metadata failed: %v", logPfx, err)
		_ = d.tagRepo.UpdateSyncStatus(mac, "error")
		return
	}
	log.Printf("%s metadata OK (%dx%d %s %d bytes)", logPfx, height, width, colorMode, len(eslBin))

	// ── 3. Image Data Chunks (CMD 0x12) → ACK 0x13, up to 3 retries ─────────
	totalChunks := (len(eslBin) + maxChunkPayload - 1) / maxChunkPayload
	for seq := 0; seq < totalChunks; seq++ {
		start := seq * maxChunkPayload
		end := start + maxChunkPayload
		if end > len(eslBin) {
			end = len(eslBin)
		}
		payload := make([]byte, 2+end-start)
		binary.LittleEndian.PutUint16(payload[0:2], uint16(seq))
		copy(payload[2:], eslBin[start:end])
		frame := buildFrame(macBytes, 0x12, payload)

		sent := false
		for retry := 0; retry < maxChunkRetries; retry++ {
			if err := d.wsManager.SendWithAck(tag.GatewayID, frame, 0x13, 2*time.Second); err == nil {
				sent = true
				break
			} else {
				log.Printf("%s chunk %d/%d retry %d: %v", logPfx, seq+1, totalChunks, retry+1, err)
			}
		}
		if !sent {
			log.Printf("%s chunk %d failed after %d retries", logPfx, seq, maxChunkRetries)
			_ = d.tagRepo.UpdateSyncStatus(mac, "error")
			return
		}
	}
	log.Printf("%s all %d chunks sent", logPfx, totalChunks)

	// ── 4. Refresh trigger (CMD 0x14) → ACK 0x15 (timeout 15s, BLE+EPD) ─────
	if err := d.wsManager.SendWithAck(tag.GatewayID,
		buildFrame(macBytes, 0x14, []byte{0x01}), 0x15, 15*time.Second); err != nil {
		log.Printf("%s refresh trigger failed: %v", logPfx, err)
		_ = d.tagRepo.UpdateSyncStatus(mac, "error")
		return
	}
	log.Printf("%s refresh trigger OK", logPfx)

	// ── 5. Disconnect (CMD 0x20) → ACK 0x21 (non-fatal) ─────────────────────
	if err := d.wsManager.SendWithAck(tag.GatewayID,
		buildFrame(macBytes, 0x20, nil), 0x21, 2*time.Second); err != nil {
		log.Printf("%s disconnect: %v (ignored)", logPfx, err)
	}

	// ── Update DB ─────────────────────────────────────────────────────────────
	now := time.Now()
	if t, err := d.tagRepo.GetByMAC(mac); err == nil {
		t.SyncStatus = "synced"
		t.LastRefreshAt = &now
		_ = d.tagRepo.Update(t)
	} else {
		_ = d.tagRepo.UpdateSyncStatus(mac, "synced")
	}
	log.Printf("%s dispatch complete → synced", logPfx)
}

// ── Protocol helpers ──────────────────────────────────────────────────────────

// buildFrame 依照 USB-CDC 規格書建構封包：
//
//	[0xAA][0x55][MAC×6][CMD][LEN×2 LE][PAYLOAD×N][CRC×2 LE]
func buildFrame(mac []byte, cmd byte, payload []byte) []byte {
	n := len(payload)
	// header(2) + mac(6) + cmd(1) + len(2) + payload(n) + crc(2)
	frame := make([]byte, 2+6+1+2+n+2)
	frame[0] = 0xAA
	frame[1] = 0x55
	copy(frame[2:8], mac)
	frame[8] = cmd
	binary.LittleEndian.PutUint16(frame[9:11], uint16(n))
	copy(frame[11:], payload)
	// CRC covers mac(6) + cmd(1) + len(2) + payload(n)
	crcData := frame[2 : 11+n]
	crc := crc16(crcData)
	binary.LittleEndian.PutUint16(frame[11+n:], crc)
	return frame
}

// crc16 implements CRC-16/CCITT-FALSE (poly=0x1021, init=0xFFFF, no reflect).
func crc16(data []byte) uint16 {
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

// parseMACBytes converts "AA:BB:CC:DD:EE:FF" → 6 bytes.
func parseMACBytes(mac string) ([]byte, error) {
	hw, err := net.ParseMAC(mac)
	if err != nil {
		return nil, err
	}
	if len(hw) != 6 {
		return nil, fmt.Errorf("unexpected MAC length %d", len(hw))
	}
	return []byte(hw), nil
}
