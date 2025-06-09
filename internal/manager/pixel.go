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
    EditCount int `json:"edit_count"`
    CreatedAt time.Time `json:"created_at"`
}

func NewPixel(x int, y int, color int, uid int, edit_count int, created_at time.Time) *Pixel {
    px := &Pixel{
        X: x,
        Y: y,
        Color: color,
        UserID: uid,
        EditCount: edit_count,
        CreatedAt: created_at,
    }

    return px
}

func (px *Pixel) CreatePixel(db *sql.DB) error {
    query := "INSERT INTO pixel (x, y, color, user_id, edit_count, created_at) VALUES (?, ?, ?, ?, ?, ?)"
    _, err := db.Exec(query, px.X, px.Y, px.Color, px.UserID, px.EditCount, px.CreatedAt.Format("2006-01-02 15:04:05"))
    if err != nil {
        return err
    }

    return nil
}

func (px *Pixel) UpdatePixel(db *sql.DB) error {
    query := "UPDATE pixel SET color = ?, user_id = ?, created_at = ?, edit_count = ? WHERE x = ? AND y = ?"
    _, err := db.Exec(query, px.Color, px.UserID, px.CreatedAt.Format("2006-01-02 15:04:05"), px.EditCount + 1, px.X, px.Y)
    if err != nil {
        return err
    }
    
    user, err := GetUserWithUID(db, px.UserID)
    if err != nil {
        return err
    }
    user.updateUserTilesPlaced(db)

    return nil
}

func GetPixel(db *sql.DB, x int, y int) (*Pixel, error) {
    query := "SELECT x, y, color, user_id, edit_count, created_at FROM pixel WHERE x = ? AND y = ?"
    var pixel Pixel

    err := db.QueryRow(query, x, y).Scan(&pixel.X, &pixel.Y, &pixel.Color, &pixel.UserID, &pixel.EditCount, &pixel.CreatedAt)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("no pixel found at x: %d y: %d", x, y)
        }
        return nil, err
    }

    return &pixel, nil
}

func CreateCanvas(db *sql.DB, width int, height int) error {
    for x := range width {
        for y := range height {
            _, err := GetPixel(db, x, y)
            if err != nil {
                pixel := NewPixel(x, y, 1, 0, 0, time.Now())
                err := pixel.CreatePixel(db)
                if err != nil {
                    return err
                }
            }
        }
    }
    return nil
}

func GetCanvas(db *sql.DB, width int, height int) ([]*Pixel, error) {
    res := make([]*Pixel, width * height)
    for x := range width {
        for y := range height {
            pixel, err := GetPixel(db, x, y)
            if err != nil {
                return nil, err
            }
            res[y * width + x] = pixel
        }
    }
    return res, nil
}
