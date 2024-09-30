package models

import "time"

type Pixel struct {
    X int `json:"x"`
    Y int `json:"y"`
    Color int `json:"color"`
    UserID int `json:"user_id"`
    CreatedAt time.Time `json:"created_at"`
}
