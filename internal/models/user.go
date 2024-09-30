package models

type User struct {
    Id int `json:"id"`
    Username string `json:"username"`
    Department int `json:"department"`
    TilesPlaced int `json:"tiles_placed"`
}
