package handler

import (
	"log"
	"net/http"

	"esl-backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允許跨域請求
	},
}

// GatewayWSHandler 負責處理 Gateway 的 WebSockets
func GatewayWSHandler(c *gin.Context) {
	gatewayID := c.Param("id")
	if gatewayID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gateway ID is required"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade websocket connection: %v\n", err)
		return
	}
	defer conn.Close()

	service.AddConnection(gatewayID, conn)
	defer service.RemoveConnection(gatewayID)

	for {
		messageType, p, err := conn.ReadMessage()
		if err != nil {
			log.Printf("Gateway %s disconnected or error: %v\n", gatewayID, err)
			break
		}

		if messageType == websocket.TextMessage {
			log.Printf("Received unexpected TEXT message from gateway: %s\n", string(p))
		} else if messageType == websocket.BinaryMessage {
			log.Printf("Received BINARY message from gateway %s, length: %d\n", gatewayID, len(p))
			service.HandleIncomingMessage(gatewayID, p)
		}
	}
}
