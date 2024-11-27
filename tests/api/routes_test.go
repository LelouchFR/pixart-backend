package api_test

import (
	"testing"
)

/*
1. Make a test to show that only /ws will return 401
2. Make a test to show that you have to pass from /login (-> otp) to /ws?otp=...
*/
func TestRoutes(t *testing.T) {
    t.Run("ConnectDirectlyToWS", func(t *testing.T) {})
    t.Run("ConnectCorrectlyToWS", func(t *testing.T) {})
}
