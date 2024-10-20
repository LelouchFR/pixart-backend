package manager

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type User struct {
    Id int `json:"id"`
    Username string `json:"username"`
    Password string `json:"password"`
    Department int `json:"department"`
    TilesPlaced int `json:"tiles_placed"`
}

func NewUser(id int, username string, password string, department int) *User {
    usr := &User{
        Id: id,
        Username: username,
        Password: password,
        Department: department,
        TilesPlaced: 0,
    }

    return usr
}

func (usr *User) CreateUser(db *sql.DB) error {
    query := "INSERT INTO user VALUES (?, ?, ?, ?, 0)"
    _, err := db.Exec(query, usr.Id, usr.Username, usr.Password, usr.Department)
    if err != nil {
        return err
    }

    return nil
}

func (usr *User) DeleteUser(db *sql.DB) error {
    query := "DELETE FROM user WHERE id = ? AND username = ?"
    _, err := db.Exec(query, usr.Id, usr.Username)
    if err != nil {
        return err
    }

    fmt.Printf("User '%s' has been deleted\n", usr.Username)
    return nil
}

func (usr *User) updateUser(db *sql.DB, id int, username string, department int) error {
    query := "UPDATE user SET id = ?, username = ?, department = ? WHERE id = ? AND username = ? AND department = ?"
    _, err := db.Exec(query, id, username, department, usr.Id, usr.Username, usr.Department)
    if err != nil {
        return err
    }

    fmt.Printf("User %s has been updated successfully", username)
    return nil
}

func (usr *User) updateUserTilesPlaced(db *sql.DB) error {
    usr.TilesPlaced++
    query := "UPDATE user SET tiles_placed = ? WHERE id = ? AND username = ?"
    _, err := db.Exec(query, usr.TilesPlaced, usr.Id, usr.Username)
    if err != nil {
        return err
    }

    fmt.Printf("%s has placed a tile (n: %d)\n", usr.Username, usr.TilesPlaced)
    return nil
}

func GetUser(db *sql.DB, username string) (*User, error) {
    query := "SELECT id, username, password, department, tiles_placed FROM user WHERE username = ?"
    var user User

    err := db.QueryRow(query, username).Scan(&user.Id, &user.Username, &user.Password, &user.Department, &user.TilesPlaced)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("no user found with username: %s", username)
        }
        return nil, err
    }

    return &user, nil
}

func GetUserWithUID(db *sql.DB, user_id int) (*User, error) {
    query := "SELECT id, username, password, department, tiles_placed FROM user WHERE id = ?"
    var user User

    err := db.QueryRow(query, user_id).Scan(&user.Id, &user.Username, &user.Password, &user.Department, &user.TilesPlaced)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("no user found with username: %d", user_id)
        }
        return nil, err
    }

    return &user, nil
}
