package manager_test

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/LelouchFR/pixart-backend/internal/manager"
	"github.com/LelouchFR/pixart-backend/internal/utils"
)

/*
1. Create a pixel into the Database
2. Update a pixel into the Database
3. Get pixel from the Database
4. Create a canvas 10x10 into the Database
5. Update the 10x10 canvas to 15x15 into the Database
*/
func TestPixel(t *testing.T) {
    env, err := utils.NewEnvFile("../../.github/.env_example")
    if err != nil {
        t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
    }

    db, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", env.MySQL.User, env.MySQL.Password, env.MySQL.Host, env.MySQL.Port, env.MySQL.TestDatabase))
    if err != nil {
        t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
    }

    defer func() {
        query := "DELETE FROM pixel WHERE user_id >= 0"

        _, err = db.Exec(query)
        if err != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        }

        db.Close()
    }()

    user := manager.NewUser(1, "JohnDoe", "password", 1)
    err = user.CreateUser(db)
    if err != nil {
        t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
    }

    t.Run("CreatePixelIntoDB", func(t *testing.T) {
        pixel := manager.NewPixel(0, 0, 1, 1, 0, time.Now())

        err = pixel.CreatePixel(db)
        if err != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        }
    })

    t.Run("UpdatePixelIntoDB", func(t *testing.T) {
        pixel := manager.NewPixel(0, 0, 2, 1, 1, time.Now())

        err = pixel.UpdatePixel(db)
        if err != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        }
    })

    t.Run("GetPixelFromDB", func(t *testing.T) {
        pixel, err := manager.GetPixel(db, 0, 0)
        if err != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        } 

        assertPixel := manager.NewPixel(0, 0, 2, 1, 1, pixel.CreatedAt)
        if pixel.X == assertPixel.X &&
            pixel.Y == assertPixel.Y &&
            pixel.Color == assertPixel.Color &&
            pixel.EditCount == assertPixel.EditCount &&
            pixel.CreatedAt.Format("2006-01-02 15:04:05") == assertPixel.CreatedAt.Format("2006-01-02 15:04:05") {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        }
    })

    t.Run("CreateCanvasIntoDB", func(t *testing.T) {
        // creating one first 10x10
        err = manager.CreateCanvas(db, 10, 10)
        if err != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        }

        // changing from 10x10 to 15x15
        err = manager.CreateCanvas(db, 15, 15)
        if err != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        }
    })

    t.Run("GetCanvasFromDB", func(t *testing.T) {
        _, err := manager.GetCanvas(db, 15, 15)
        if err != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
        }
    })

    err = user.DeleteUser(db)
    if err != nil {
        t.Errorf("Normal case failed: expected nil, instead got '%s'", err)
    }
}
