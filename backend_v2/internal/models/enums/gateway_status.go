package enums

type GatewayStatus string

const (
	GatewayStatusOnline     GatewayStatus = "online"     // WebSocket 已連線
	GatewayStatusOffline    GatewayStatus = "offline"    // 斷線或從未連線
	GatewayStatusConnecting GatewayStatus = "connecting" // WS 握手中
)

func (s GatewayStatus) IsValid() bool {
	switch s {
	case GatewayStatusOnline, GatewayStatusOffline, GatewayStatusConnecting:
		return true
	}
	return false
}

func (s GatewayStatus) String() string { return string(s) }
