package service

import (
	"fmt"
	"time"
)

const monthYearLayout = "01-2006"

func ParseMonthYear(value string) (time.Time, error) {
	date, err := time.Parse(monthYearLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("date must match MM-YYYY format: %w", err)
	}

	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

func FormatMonthYear(value time.Time) string {
	return value.UTC().Format(monthYearLayout)
}

func parseOptionalMonthYear(value *string) (*time.Time, error) {
	if value == nil || *value == "" {
		return nil, nil
	}

	date, err := ParseMonthYear(*value)
	if err != nil {
		return nil, err
	}

	return &date, nil
}
