package manager

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
    "github.com/LelouchFR/pixart-backend/internal/models"
)

func CreateUser(db *sql.DB, id int, username string, department int) (error) {
    query := "INSERT INTO user VALUES (?, ?, ?, 0)"
    _, err := db.Exec(query, id, username, department)
    if err != nil {
        return err
    }

    return nil
}

func DeleteUser(db *sql.DB, id int, username string) (error) {
    query := "DELETE FROM user WHERE id = ? AND username = ?"
    _, err := db.Exec(query, id, username)
    if err != nil {
        return err
    }

    fmt.Printf("User '%s' has been deleted\n", username)
    return nil
}

func UpdateUser(db *sql.DB, id int, username string, department int, tiles_placed int) (error) {
    query := "UPDATE SET id = ?, username = ?, department = ?, tiles_placed = ?"
    _, err := db.Exec(query, id, username, department, tiles_placed)
    if err != nil {
        return err
    }

    fmt.Printf("User %s has been updated successfully", username)
    return nil
}

func UpdateUserID(db *sql.DB, id int, username string) (error) {
    query := "UPDATE SET id = ? WHERE user = ?"
    _, err := db.Exec(query, id, username)
    if err != nil {
        return err
    }

    fmt.Printf("user %s's id has been changed to %d", username, id)
    return nil
}

func UpdateUserTilesPlaced(db *sql.DB, id int, username string, tiles_placed int) (error) {
    query := "UPDATE SET tiles_placed = ? WHERE id = ? AND username = ?"
    _, err := db.Exec(query, tiles_placed, id, username)
    if err != nil {
        return err
    }

    fmt.Printf("%s has placed a tile (n: %d)", username, tiles_placed)
    return nil
}

func GetUser(db *sql.DB, username string) (*models.User, error) {
    query := "SELECT id, username, department, tiles_placed FROM user WHERE username = ?"
    var user models.User

    err := db.QueryRow(query, username).Scan(&user.Id, &user.Username, &user.Department, &user.TilesPlaced)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("no user found with username: %s", username)
        }
        return nil, err
    }

    return &user, nil
}

func GetUserWithUID(db *sql.DB, id int) (*models.User, error) {
    query := "SELECT id, username, department, tiles_placed FROM user WHERE id = ?"
    var user models.User

    err := db.QueryRow(query, id).Scan(&user.Id, &user.Username, &user.Department, &user.TilesPlaced)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("no user found with id: %d", id)
        }
        return nil, err
    }

    return &user, nil
}
