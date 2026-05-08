package main

import (
	"encoding/binary"
	"encoding/hex"
	"log"
	"strings"
	"time"

	"go.bug.st/serial"
)

// 根據 usb-cdc_protocol_spec.md 定義的 Command
const (
	CmdPing           = 0x01
	CmdPingAck        = 0x02
	CmdImageMeta      = 0x10
	CmdImageMetaAck   = 0x11
	CmdImageData      = 0x12
	CmdImageDataAck   = 0x13
	CmdRefresh        = 0x14
	CmdRefreshAck     = 0x15
	CmdDisconnect     = 0x20
	CmdDisconnectAck  = 0x21
)

var serialPort serial.Port

// 初始化實體 Serial Port (或者 Windows 的 COM port)
func initSerialPort() (serial.Port, error) {
	mode := &serial.Mode{
		BaudRate: 115200,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	}

	port, err := serial.Open(SerialPort, mode)
	if err != nil {
		return nil, err
	}
	// 設定讀取 Timeout (符合 Spec 規範)
	err = port.SetReadTimeout(100 * time.Millisecond)
	if err != nil {
		return nil, err
	}

	serialPort = port
	return port, nil
}

// UpdateESL 是主要對電子紙下指令的流程 (依據 Specification 的 State Machine)
func UpdateESL(mac string, width int, height int, colorMode byte, imgData []byte) {
	if serialPort == nil {
		log.Printf("SIMULATION: Successfully sent image to ESL %s", mac)
		return
	}

	log.Printf("------- STARTING ESL UPDATE: %s -------", mac)

	// 1. Ping 階段 (Timeout 2000ms)
	log.Println("1. Pinging Device...")
	if err := sendWithAck(mac, CmdPing, nil, CmdPingAck, 2000); err != nil {
		log.Printf("Ping failed: %v", err)
		return
	}

	// 2. Metadata 階段 (Timeout 1000ms)
	log.Printf("2. Sending Metadata (W:%d, H:%d, Color:%d, Size:%d bytes)", width, height, colorMode, len(imgData))
	metaPayload := make([]byte, 9)
	binary.LittleEndian.PutUint16(metaPayload[0:2], uint16(width))
	binary.LittleEndian.PutUint16(metaPayload[2:4], uint16(height))
	metaPayload[4] = colorMode
	binary.LittleEndian.PutUint32(metaPayload[5:9], uint32(len(imgData)))

	if err := sendWithAck(mac, CmdImageMeta, metaPayload, CmdImageMetaAck, 1000); err != nil {
		log.Printf("Metadata failed: %v", err)
		return
	}

	// 3. Data 傳輸階段 (Chunk Size = 256)
	log.Println("3. Sending Image Chunks...")
	chunkSize := 256
	totalChunks := (len(imgData) + chunkSize - 1) / chunkSize

	for i := 0; i < totalChunks; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if end > len(imgData) {
			end = len(imgData)
		}
		
		chunkData := imgData[start:end]
		payload := make([]byte, 2+len(chunkData))
		binary.LittleEndian.PutUint16(payload[0:2], uint16(i)) // Sequence ID
		copy(payload[2:], chunkData)

		// 每個 Chunk 最多重試 3 次
		success := false
		for retry := 1; retry <= 3; retry++ {
			log.Printf("   -> Chunk %d/%d (Retry %d)...", i+1, totalChunks, retry)
			err := sendWithAck(mac, CmdImageData, payload, CmdImageDataAck, 1000)
			if err == nil {
				success = true
				break
			}
		}
		if !success {
			log.Printf("Failed to send chunk %d after 3 retries. Aborting update.", i)
			return
		}
	}

	// 4. Refresh 階段 (Timeout 1000ms)
	log.Println("4. Triggering Display Refresh...")
	if err := sendWithAck(mac, CmdRefresh, []byte{0x01}, CmdRefreshAck, 1000); err != nil {
		log.Printf("Refresh trigger failed: %v", err)
		return
	}

	log.Printf("------- ESL UPDATE COMPLETED: %s -------", mac)
}

// sendWithAck 負責發送並阻塞等待裝置回覆
func sendWithAck(mac string, cmd byte, payload []byte, expectedAckCmd byte, timeoutMs int) error {
	frame := buildFrame(mac, cmd, payload)
	
	// 清空既有的 buffer 避免讀到舊資料
	serialPort.ResetInputBuffer()
	
	// 發送指令
	_, err := serialPort.Write(frame)
	if err != nil {
		log.Printf("Serial write error: %v", err)
		return err
	}

	// 等待 ACK
	deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	buf := make([]byte, 1024)
	
	// 簡單的阻塞讀取實作 (為了穩定性，正式上線可換成 state machine parser)
	for time.Now().Before(deadline) {
		n, err := serialPort.Read(buf)
		if err != nil {
			continue // 可能是 timeout，繼續等
		}
		if n > 0 {
			// 在真實環境下，需要驗證 Header 0xAA 0x55 跟 MAC 以及 Cmd
			// 為了簡化，我們尋找封包中的 Command 位置
			for i := 0; i < n-8; i++ {
				if buf[i] == 0xAA && buf[i+1] == 0x55 {
					// 找到 Header，檢查 Command
					if buf[i+8] == expectedAckCmd {
						// 檢查狀態碼是否有發生 NACK (通常 Payload 的第一個 byte = 0x00 為 OK)
						if i+11 < n {
							status := buf[i+11]
							if status == 0x00 {
								return nil // 成功
							} else {
								return log.Output(1, "Received NACK status")
							}
						}
						return nil // 如果沒有 payload 也是當作成功
					}
				}
			}
		}
	}

	return log.Output(1, "timeout waiting for ACK")
}

// buildFrame 將資料打包成 usb-cdc_protocol_spec.md 指定的封包格式
func buildFrame(mac string, cmd byte, payload []byte) []byte {
	frame := make([]byte, 0)
	frame = append(frame, 0xAA, 0x55) // Header
	
	// MAC Address (6 bytes)
	macBytes := make([]byte, 6)
	parts := strings.Split(mac, ":")
	for i, p := range parts {
		if i < 6 {
			b, _ := hex.DecodeString(p)
			if len(b) > 0 { macBytes[i] = b[0] }
		}
	}
	
	crcData := make([]byte, 0)
	crcData = append(crcData, macBytes...)
	crcData = append(crcData, cmd)
	
	lenBuf := make([]byte, 2)
	binary.LittleEndian.PutUint16(lenBuf, uint16(len(payload)))
	crcData = append(crcData, lenBuf...)
	crcData = append(crcData, payload...)
	
	crc := calculateCRC16(crcData)
	
	frame = append(frame, crcData...)
	frame = append(frame, byte(crc&0xFF), byte(crc>>8)) // LSB, MSB
	
	return frame
}

// calculateCRC16 使用 CRC-16/CCITT-FALSE
func calculateCRC16(data []byte) uint16 {
	crc := uint16(0xFFFF)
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