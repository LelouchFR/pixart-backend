package utils

import "time"

func ToTime(str string) (*time.Time, error) {
    date, err := time.Parse(time.RFC3339, str)
    if err != nil {
        return nil, err
    }

    return &date, nil
}
