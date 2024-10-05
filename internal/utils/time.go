package utils

import "time"

func ToTime(str string) *time.Time {
    date, err := time.Parse("2024-10-02 21:33:17.591865161", str)
    if err != nil {
        return nil
    }

    return &date
}
