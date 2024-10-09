package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"github.com/LelouchFR/pixart-backend/internal/manager"
    "github.com/LelouchFR/pixart-backend/internal/websocket"
)

func SetupRoutes(db *sql.DB) {
    ctx := context.Background()
    wsmanager := websocket.NewManager(ctx)

    http.HandleFunc("/ws", wsmanager.ServeWS)
    http.HandleFunc("/login", wsmanager.LoginHandler)

    http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
        username := r.URL.Query().Get("username")
        if username == "" {
            http.Error(w, "Missing username parameter", http.StatusBadRequest)
            return
        }

        user, err := manager.GetUser(db, username)
        if err != nil {
            http.Error(w, fmt.Sprintf("Error fetching user: %v", err), http.StatusInternalServerError)
            return
        }

        fmt.Fprintf(w, "User: %+v\n", user)
    })

    http.HandleFunc("/create", func(w http.ResponseWriter, r *http.Request) {
        id, err := strconv.Atoi(r.URL.Query().Get("id"))
        if err != nil {
            http.Error(w, "Error: id is not a number or is missing", http.StatusBadRequest)
            return
        }
        department, err := strconv.Atoi(r.URL.Query().Get("department"))
        if err != nil {
            http.Error(w, "Error: department is not a number or is missing", http.StatusBadRequest)
            return
        }
        username := r.URL.Query().Get("username")

        user := manager.NewUser(id, username, department)

        err = user.CreateUser(db) // since user can't be ""
        if username == "" || err != nil {
            http.Error(w, fmt.Sprintf("Error Creating user: %v", err), http.StatusInternalServerError)
            return
        }


        fmt.Printf("New user %s has been created\n", username)
    })

    http.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
        user, err := manager.GetUser(db, r.URL.Query().Get("username"))
        if err != nil {
            http.Error(w, "Error: username is missing or nil", http.StatusBadRequest)
            return
        }

        err = user.DeleteUser(db)
        if user.Username == "" || err != nil {
            http.Error(w, fmt.Sprintf("Error Deleting user: %v", err), http.StatusInternalServerError)
            return
        }

        fmt.Printf("User %s has been deleted successfully\n", user.Username)
    })
}
