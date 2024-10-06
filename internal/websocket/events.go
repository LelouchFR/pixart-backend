package websocket

import (
	"encoding/json"
)

type Event struct {
    Type string `json:"type"`
    Payload json.RawMessage `json:"payload"`
}

type EventHandler func(event Event, c *Client) error

const (
    EventSendPixel = "send_pixel"
)

type SendMessageEvent struct {
    Message string `json:"message"`
    From string `json:"from"`
}
