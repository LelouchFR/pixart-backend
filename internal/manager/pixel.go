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

    return nil
}

func GetPixel(db *sql.DB, x int, y int, color int) (*models.Pixel, error) {
    query := fmt.Sprintf("SELECT * from pixel WHERE x = %d AND y = %d", x, y)
    var pixel models.Pixel

    err := db.QueryRow(query, x, y).Scan(&pixel.X, &pixel.Y, &pixel.Color, &pixel.CreatedAt)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("no pixel found at x: %d y: %d", x, y)
        }
        return nil, err
    }

    return &pixel, nil
}
