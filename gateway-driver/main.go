package main

import (
	"encoding/binary"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// Config 環境變數設定
var (
	GatewayID  = getEnv("GATEWAY_ID", "default-gateway-id")
	BackendURL = getEnv("BACKEND_WS_URL", "ws://localhost:8086/api/v1/ws/gateways/")
	SerialPort = getEnv("SERIAL_PORT", "/dev/ttyUSB0")
	BaudRate   = getEnv("BAUD_RATE", "115200")
)

func main() {
	log.Printf("Starting Gateway Driver (binary bridge mode) for ID: %s", GatewayID)

	// 初始化串口（宣告在 protocol.go）
	_, err := initSerialPort()
	if err != nil {
		log.Printf("Warning: serial port %s unavailable: %v — running in SIMULATION mode", SerialPort, err)
	} else {
		defer serialPort.Close()
	}

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	go func() {
		for {
			connectBackend()
			log.Println("Disconnected. Reconnecting in 5 seconds...")
			time.Sleep(5 * time.Second)
		}
	}()

	<-interrupt
	log.Println("Shutting down Gateway Driver...")
}

// connectBackend 建立 WebSocket 連線，作為後端 ↔ 串口的雙向二進位橋接器
func connectBackend() {
	wsURL := BackendURL + GatewayID
	log.Printf("Connecting to backend: %s", wsURL)

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		log.Printf("WebSocket dial error: %v", err)
		return
	}
	defer conn.Close()
	log.Println("WebSocket connected to backend!")

	var wsMu sync.Mutex
	done := make(chan struct{})

	// 從後端 WebSocket 接收二進位指令，轉發至串口；串口回覆再送回 WebSocket
	go func() {
		defer close(done)
		for {
			msgType, data, err := conn.ReadMessage()
			if err != nil {
				log.Printf("WebSocket read error: %v", err)
				return
			}

			if msgType != websocket.BinaryMessage {
				log.Printf("Ignoring non-binary WS message (type=%d)", msgType)
				continue
			}

			// 解析收到的 frame，取出 MAC 和 CMD 便於 log
			if len(data) >= 11 {
				cmd := data[8]
				mac := data[2:8]
				log.Printf("[GW→Serial] CMD=0x%02X MAC=%02X:%02X:%02X:%02X:%02X:%02X len=%d",
					cmd, mac[0], mac[1], mac[2], mac[3], mac[4], mac[5], len(data))
			}

			if serialPort == nil {
				// ── SIMULATION MODE ────────────────────────────────────────────────
				// 沒有實體串口時，模擬回傳 ACK 讓後端流程可以跑完
				ack := simulateACK(data)
				if ack != nil {
					wsMu.Lock()
					conn.WriteMessage(websocket.BinaryMessage, ack)
					wsMu.Unlock()
				}
				continue
			}

			// ── 實體串口模式 ───────────────────────────────────────────────────────
			// 清除 input buffer 避免讀到殘留舊資料
			serialPort.ResetInputBuffer()

			// 將後端的 binary frame 原封不動寫入串口
			if _, err := serialPort.Write(data); err != nil {
				log.Printf("Serial write error: %v", err)
				continue
			}

			// 讀取串口的 ACK 回應（最多等 15 秒，Refresh 最久）
			ackData := readSerialResponse(15 * time.Second)
			if ackData == nil {
				log.Printf("Serial ACK timeout for CMD=0x%02X", data[8])
				continue
			}

			log.Printf("[Serial→GW] ACK len=%d CMD=0x%02X", len(ackData), ackData[8])

			// 將串口的 ACK 回傳至後端 WebSocket
			wsMu.Lock()
			conn.WriteMessage(websocket.BinaryMessage, ackData)
			wsMu.Unlock()
		}
	}()

	<-done
}

// readSerialResponse 從串口讀取並組裝完整封包
func readSerialResponse(timeout time.Duration) []byte {
	deadline := time.Now().Add(timeout)
	buf := make([]byte, 1024)
	var acc []byte

	for time.Now().Before(deadline) {
		n, _ := serialPort.Read(buf)
		if n > 0 {
			acc = append(acc, buf[:n]...)
		}
		// 嘗試從累積 buffer 中解析完整封包
		if frame := extractFrame(acc); frame != nil {
			return frame
		}
		if n == 0 {
			time.Sleep(5 * time.Millisecond)
		}
	}
	return nil
}

// extractFrame 從 byte slice 中取出第一個完整合法封包
func extractFrame(data []byte) []byte {
	for len(data) >= 2 {
		if data[0] == 0xAA && data[1] == 0x55 {
			if len(data) < 13 {
				return nil // 資料不足，繼續等
			}
			payloadLen := int(binary.LittleEndian.Uint16(data[9:11]))
			totalLen := 13 + payloadLen
			if len(data) < totalLen {
				return nil // 資料不足，繼續等
			}
			frame := make([]byte, totalLen)
			copy(frame, data[:totalLen])
			return frame
		}
		data = data[1:]
	}
	return nil
}

// simulateACK 在沒有實體串口時，依照指令模擬 OK ACK 讓開發測試可以通過
func simulateACK(reqFrame []byte) []byte {
	if len(reqFrame) < 11 {
		return nil
	}
	mac := reqFrame[2:8]
	cmd := reqFrame[8]
	ackCmd := cmd + 1 // ACK 指令 = 指令 + 1（0x01→0x02, 0x10→0x11...）

	var payload []byte
	switch cmd {
	case 0x12: // DataChunk ACK payload = [seqLo, seqHi, 0x00]
		if len(reqFrame) >= 13 {
			payload = []byte{reqFrame[11], reqFrame[12], 0x00}
		} else {
			payload = []byte{0x00, 0x00, 0x00}
		}
	default:
		payload = []byte{0x00} // 其他指令 ACK payload = [0x00] OK
	}

	pLen := len(payload)
	frame := make([]byte, 0, 13+pLen)
	frame = append(frame, 0xAA, 0x55)
	frame = append(frame, mac...)
	frame = append(frame, ackCmd)
	frame = append(frame, byte(pLen&0xFF), byte(pLen>>8))
	frame = append(frame, payload...)
	crc := calculateCRC16(frame[2:])
	frame = append(frame, byte(crc&0xFF), byte(crc>>8))

	log.Printf("[SIM] ACK CMD=0x%02X payload=%X", ackCmd, payload)
	return frame
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
