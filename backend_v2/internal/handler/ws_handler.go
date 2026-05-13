package handler

import (
	"log"
	"net/http"

	"esl_backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type WSHandler struct {
	wsManager *service.WSManager
}

func NewWSHandler(wsManager *service.WSManager) *WSHandler {
	return &WSHandler{wsManager: wsManager}
}

func (h *WSHandler) Handle(c *gin.Context) {
	gatewayID := c.Param("id")
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("[WS] upgrade error for gateway %s: %v", gatewayID, err)
		return
	}
	defer conn.Close()

	h.wsManager.Register(gatewayID, conn)
	defer h.wsManager.Unregister(gatewayID)

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		h.wsManager.HandleIncoming(gatewayID, msg)
	}
}
