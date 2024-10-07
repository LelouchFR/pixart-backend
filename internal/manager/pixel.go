package manager

import (
	"database/sql"
	"fmt"
	"time"
)

type Pixel struct {
    X int `json:"x"`
    Y int `json:"y"`
    Color int `json:"color"`
    UserID int `json:"user_id"`
    CreatedAt string `json:"created_at"` // converted to time.Time after getting recieved
}

func NewPixel(x int, y int, color int, uid int, created_at string) *Pixel {
    px := &Pixel{
        X: x,
        Y: y,
        Color: color,
        UserID: uid,
        CreatedAt: created_at,
    }

    return px
}

func (px *Pixel) createPixel(db *sql.DB) error {
    query := "INSERT INTO pixel (x, y, color, user_id, created_at) VALUES (?, ?, ?, ?, ?)"
    _, err := db.Exec(query, px.X, px.Y, px.Color, px.UserID, px.CreatedAt)
    if err != nil {
        return err
    }

    return nil
}

func (px *Pixel) updatePixel(db *sql.DB, color int, username string, created_at time.Time) error {
    query := "UPDATE SET color = ?, username = ?, created_at = ? WHERE  x = ? AND y = ?"
    _, err := db.Exec(query, color, username, created_at, px.X, px.Y)
    if err != nil {
        return err
    }
    
    user, err := GetUser(db, username)
    if err != nil {
        return err
    }
    user.updateUserTilesPlaced(db)

    return nil
}

func GetPixel(db *sql.DB, x int, y int) (*Pixel, error) {
    query := "SELECT * FROM pixel WHERE x = ? AND y = ?"
    var pixel Pixel

    err := db.QueryRow(query, x, y).Scan(&pixel.X, &pixel.Y, &pixel.Color, &pixel.UserID,  &pixel.CreatedAt)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("no pixel found at x: %d y: %d", x, y)
        }
        return nil, err
    }

    return &pixel, nil
}

func CreateCanvas(db *sql.DB, width int, height int) error {
    for x := 0; x <= width; x++ {
        for y := 0; y <= height; y++ {
            _, err := GetPixel(db, x, y)
            if err != nil {
                pixel := NewPixel(x, y, 0, 0, fmt.Sprintf("%v", time.Now()))
                err := pixel.createPixel(db)
                if err != nil {
                    return err
                }
            }
        }
    }

    return nil
}
