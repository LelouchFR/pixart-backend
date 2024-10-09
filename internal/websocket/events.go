package websocket

import (
	"encoding/json"

	"github.com/LelouchFR/pixart-backend/internal/manager"
)

type Event struct {
    Type string `json:"type"`
    Payload json.RawMessage `json:"payload"`
}

type EventHandler func(event Event, c *Client) error

const (
    EventSendPixel = "send_pixel"
)

type SendPixelEvent struct {
    Pixel manager.Pixel `json:"pixel"`
    From string `json:"from"`
}
