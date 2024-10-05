package models

type Pixel struct {
    X int `json:"x"`
    Y int `json:"y"`
    Color int `json:"color"`
    UserID int `json:"user_id"`
    CreatedAt string `json:"created_at"` // converted to time.Time after getting recieved
}
