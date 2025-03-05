package utils_test

import (
	"testing"

	"github.com/LelouchFR/pixart-backend/internal/utils"
)

/*
1. Try to acces a file that doesn't exist
2. Try to acces a file that exists, and checks if values of the struct are nil
*/
func TestEnvFile(t *testing.T) {
    // First env file should be nil, second one should be *utils.EnvFile
    var envFiles [2]*utils.EnvFile
    var err error

    t.Run("NilEnvFile", func(t *testing.T) {
        envFiles[0], err = utils.NewEnvFile(".env")
        if envFiles[0] != nil {
            t.Errorf("Normal case failed: expected nil, instead got '%v'", envFiles[0].MySQL)
        }
    })

    t.Run("ValidEnvFile", func(t *testing.T) {
        envFiles[1], err = utils.NewEnvFile("../../.github/.env_example")
        if envFiles[1] == nil {
            t.Errorf("Normal case failed: expected valid EnvFile (values from .github/.env_example), instead got '%s'", err)
        }

        if envFiles[1].MySQL == nil {
            t.Errorf("Normal case failed: expected &{root pixart pixart_test root root localhost 3306} (values from .github/.env_example), instead got '%v'", envFiles[1].MySQL)
        }
    })
}
