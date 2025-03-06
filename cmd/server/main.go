package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/LelouchFR/pixart-backend/internal/api"
	"github.com/LelouchFR/pixart-backend/internal/manager"
	"github.com/LelouchFR/pixart-backend/internal/utils"
    "github.com/rs/cors"
)

func main() {
    env, err := utils.NewEnvFile(".env")
    if err != nil {
        log.Fatal(err)
    }
    // connect to the database
    db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", env.MySQL.User, env.MySQL.Password, env.MySQL.Host, env.MySQL.Port, env.MySQL.Database))
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // initialize canvas in db
    err = manager.CreateCanvas(db, 100, 100) // does not delete existing placed pixels
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Finished creating/updating the canvas")

    // setup routes
    api.SetupRoutes(db)

    c := cors.New(cors.Options{
        AllowedOrigins: []string{"*"},
        AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
        AllowedHeaders: []string{"*"},
        AllowCredentials: true,
    })

    handler := c.Handler(http.DefaultServeMux)
    // mysql server on port 3306
    // backend on port 8080
    // frontend on port 5173
    fmt.Println("Opening Backend on port 8080 (https://localhost:8080/)")
    log.Fatal(http.ListenAndServeTLS(":8080", "server.crt", "server.key", handler))
}
