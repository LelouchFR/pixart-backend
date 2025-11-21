package websocket

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

var (
    pongWait = 20 * time.Second
    pingInterval = (pongWait * 9) / 10
)

type ClientList map[*Client]bool

type Client struct {
    connection *websocket.Conn
    manager *Manager

    // egress is used to avoid concurrent writes on the ws conn
    egress chan Event
	ctx context.Context
	cancel context.CancelFunc
}

func NewClient(conn *websocket.Conn, manager *Manager) *Client {
	ctx, cancel := context.WithCancel(context.Background())

    return &Client{
        connection: conn,
        manager: manager,
        egress: make(chan Event),
		ctx: ctx,
		cancel: cancel,
    }
}

func (c *Client) readMessages() {
    defer func() {
		c.cancel()
        c.manager.removeClient(c)
    }()

    if err := c.connection.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
        log.Println(err)
        return
    }

    c.connection.SetReadLimit(512)
    c.connection.SetPongHandler(c.pongHandler)

    for {
        _, payload, err := c.connection.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                log.Printf("error reading message: %v\n", err)
            }
            break
        }

        var request Event
        if err := json.Unmarshal(payload, &request); err != nil {
            log.Printf("error marshalling event: %v", err)
            break
        }

        if err := c.manager.routeEvent(request, c); err != nil {
            log.Printf("error handling event: %v", err)
        }
    }
}

func (c *Client) writeMessages() {
    defer func() {
        c.manager.removeClient(c)
    }()

    ticker := time.NewTicker(pingInterval)
    
    for {
        select {
        case message, ok := <-c.egress:
            if !ok {
                log.Println("egress channel closed")
                return
            }

            data, err := json.Marshal(message)
            if err != nil {
                log.Println(err)
                return
            }

            if err := c.connection.WriteMessage(websocket.TextMessage, data); err != nil {
                log.Printf("failed to send message: %v", err)
                return
            }

            log.Println("message sent")

        case <-ticker.C:
            log.Println("ping")
            
            if err := c.connection.WriteMessage(websocket.PingMessage, []byte(``)); err != nil {
                log.Println("writemsg err: ", err)
                return
            }

        case <- c.ctx.Done():
            log.Println("writemsg: done signal received, exiting")
            return
        }
    }
}

func (c *Client) pongHandler(pongMsg string) error {
    log.Println("pong")
    return c.connection.SetReadDeadline(time.Now().Add(pongWait))
}
