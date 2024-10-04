package manager

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/LelouchFR/pixart-backend/internal/models"
)

func UpdatePixel(db *sql.DB, x int, y int, color int, uid int, created_at time.Time) (error) {
    query := "UPDATE SET color = ?, user_id = ?, created_at = ? WHERE  x = ? AND y = ?"
    _, err := db.Exec(query, color, uid, created_at, x, y)
    if err != nil {
        return err
    }
    
    user, err := GetUserWithUID(db, uid)
    if err != nil {
        return err
    }
    UpdateUserTilesPlaced(db, uid, user.Username, user.TilesPlaced + 1)

    return nil
}

func GetPixel(db *sql.DB, x int, y int) (*models.Pixel, error) {
    query := "SELECT * FROM pixel WHERE x = ? AND y = ?"
    var pixel models.Pixel

    err := db.QueryRow(query, x, y).Scan(&pixel.X, &pixel.Y, &pixel.Color, &pixel.UserID, &pixel.CreatedAt)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("no pixel found at x: %d y: %d", x, y)
        }
        return nil, err
    }

    return &pixel, nil
}

func CreatePixel(db *sql.DB, x int, y int, color int, uid int, created_at time.Time) (error) {
    query := "INSERT INTO pixel (x, y, color, user_id, created_at) VALUES (?, ?, ?, ?, ?)"
    _, err := db.Exec(query, x, y, color, uid, created_at)
    if err != nil {
        fmt.Printf("error: %v\nx: %d y: %d color: %d uid: %d created_at: %v\n", err, x, y, color, uid, created_at)
        return err
    }

    return nil
}

func CreateCanvas(db *sql.DB, width int, height int) (error) {
    for x := 0; x <= width; x++ {
        for y := 0; y <= height; y++ {
            pixel, err := GetPixel(db, x, y)
            if err != nil {
                fmt.Printf("failed to get pyxel at x: %d y: %d\n", x, y)
                fmt.Printf("%s\n", err)
                err := CreatePixel(db, x, y, 0, 0, time.Now())
                if err != nil {
                    return err
                }
            } else {
                err := CreatePixel(db, pixel.X, pixel.Y, pixel.Color, pixel.UserID, pixel.CreatedAt)
                if err != nil {
                    return err
                }
            }

        }
    }

    return nil
}
