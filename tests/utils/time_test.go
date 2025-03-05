package utils_test

import (
	"testing"
	"time"

	"github.com/LelouchFR/pixart-backend/internal/utils"
)

// Check if string -> *time.Time is equal to the same value after parsing
func TestTime(t *testing.T) {
    rn := time.Now().Format(time.RFC3339)

    timeRn, err := utils.ToTime(rn)
    if err != nil {
        t.Errorf("Parsing failed: expected nil error, got '%v'", err)
    }

    if timeRn == nil {
        t.Errorf("Parsing failed: expected non-nil time, got nil")
    }

    expectedTime, err := time.Parse(time.RFC3339, rn)
    if err != nil {
        t.Fatalf("Failed to parse original time string for comparison: %v", err)
    }

    if !expectedTime.Equal(*timeRn) {
        t.Errorf("Time mismatch: expected '%v', got '%v'", expectedTime, *timeRn)
    }
}
