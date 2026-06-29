package service

import "testing"

func TestParseMonthYear(t *testing.T) {
	date, err := ParseMonthYear("07-2025")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got := FormatMonthYear(date); got != "07-2025" {
		t.Fatalf("expected formatted date to be 07-2025, got %s", got)
	}
}

func TestParseMonthYearInvalid(t *testing.T) {
	if _, err := ParseMonthYear("2025-07"); err == nil {
		t.Fatal("expected error for invalid date format")
	}
}
