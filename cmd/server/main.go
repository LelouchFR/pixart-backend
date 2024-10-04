package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/LelouchFR/pixart-backend/internal/api"
	"github.com/LelouchFR/pixart-backend/internal/manager"
	"github.com/LelouchFR/pixart-backend/internal/utils"
)


func main() {
    // connect to the database
    db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/pixart?parseTime=true", utils.GetEnvVar("MYSQLUSER"), utils.GetEnvVar("MYSQLPASSWD")))
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    err = manager.CreateCanvas(db, 11, 11)
    if err != nil {
        log.Fatal(err)
    }
    pixel, err := manager.GetPixel(db, 9, 8)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Pixel x: %d y: %d color: %d\n", pixel.X, pixel.Y, pixel.Color)


    // setup routes
    api.SetupRoutes(db)

    // mysql server on port 3306
    // backend on port 8080
    log.Fatal(http.ListenAndServe(":8080", nil))
}
