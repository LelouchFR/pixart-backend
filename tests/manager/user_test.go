package manager_test

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/LelouchFR/pixart-backend/internal/manager"
	"github.com/LelouchFR/pixart-backend/internal/utils"
)

/*
1. Create a user into the Database
2. Get a user from the Database
3. Get a user through UID from the Database
4. Delete user from the Database
*/
func TestUser(t *testing.T) {
    env, err := utils.NewEnvFile("/home/lelouch/Documents/code/golang/pixart-backend/.env")
    if err != nil {
        t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
    }

    db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s?parseTime=true", env.MySQL.User, env.MySQL.Password, env.MySQL.TestDatabase))
    if err != nil {
        t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
    }

    defer func() {
        query := "DELETE FROM user WHERE id >= 1"

        _, err = db.Exec(query)
        if err != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        }

        db.Close()
    }()

    t.Run("CreateUserIntoDB", func(t *testing.T) {
        user := manager.NewUser(1, "JohnDoe", "password", 1)

        err = user.CreateUser(db)
        if err != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        }
    })

    t.Run("GetUserFromDB", func(t *testing.T) {
        assertUser := manager.NewUser(1, "JohnDoe", "password", 1)
        user, err := manager.GetUser(db, "JohnDoe")
        if err != nil || *user != *assertUser {
            t.Errorf("Normal case failed: expected %v, instead got '%v'", assertUser, user)
        }
    })

    t.Run("GetUserUsingUIDFromDB", func(t *testing.T) {
        assertUser := manager.NewUser(1, "JohnDoe", "password", 1)
        user, err := manager.GetUserWithUID(db, 1)
        if err != nil || *user != *assertUser {
            t.Errorf("Normal case failed: expected %v, instead got '%v'", assertUser, user)
        }
    })

    t.Run("DeleteUserFromDB", func(t *testing.T) {
        user := manager.NewUser(1, "JohnDoe", "password", 2)

        err = user.DeleteUser(db)
        if err != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        }
    })
}
