package api

import (
	"context"
	"database/sql"
	"net/http"

    "github.com/LelouchFR/pixart-backend/internal/websocket"
)

func SetupRoutes(db *sql.DB) {
	ctx := context.Background()
	wsmanager := websocket.NewManager(ctx)

	http.HandleFunc("/ws", wsmanager.ServeWS)
	http.HandleFunc("/login", wsmanager.LoginHandler)
	http.HandleFunc("/create", websocket.CreateAccountHandler)
}
