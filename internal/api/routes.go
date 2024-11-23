package api

import (
	"context"
	"database/sql"
	"net/http"
    "strconv"
    "fmt"

    "github.com/LelouchFR/pixart-backend/internal/websocket"
    "github.com/LelouchFR/pixart-backend/internal/manager"
)

func SetupRoutes(db *sql.DB) {
    ctx := context.Background()
    wsmanager := websocket.NewManager(ctx)

    http.HandleFunc("/ws", wsmanager.ServeWS)
    http.HandleFunc("/login", wsmanager.LoginHandler)
    // How to secure route for account creation ?
    // TODO: getting always
    // Error trying to execute database query
    http.HandleFunc("/create", func(w http.ResponseWriter, r *http.Request) {
        websocket.HandleCORS(w, r)
        var id int
        err := db.QueryRow("SELECT MAX(id) FROM user;").Scan(&id)
        fmt.Println(err)
        if err != nil {
            http.Error(w, "Error trying to execute database query", http.StatusBadRequest)
            return
        }
        id++

        department, err := strconv.Atoi(r.URL.Query().Get("department"))
        if err != nil {
            http.Error(w, "Error: department is not a number or is missing", http.StatusBadRequest)
            return
        }

        username := r.URL.Query().Get("username")
        if username == "" {
            http.Error(w, fmt.Sprintf("Error Creating user: %v", err), http.StatusInternalServerError)
            return
        }

        password := r.URL.Query().Get("password")
        if password == "" {
            http.Error(w, fmt.Sprintf("Error Creating user: %v", err), http.StatusInternalServerError)
            return
        }

        newUser := manager.NewUser(id, username, password, department)
        err = newUser.CreateUser(db)
        if err != nil {
            http.Error(w, fmt.Sprintf("Error Creating user: %v", err), http.StatusInternalServerError)
            return
        }

        fmt.Printf("New user %s has been created\n", username)
    })
}
