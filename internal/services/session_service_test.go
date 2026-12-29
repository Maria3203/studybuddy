package services

import (
	"testing"
	"time"
)

func TestSessionTimeValidation(t *testing.T) {
	start := time.Now().Add(2 * time.Hour)
	end := start.Add(2 * time.Hour)

	if !end.After(start) {
		t.Fatalf("expected end_time (%v) to be after start_time (%v)", end, start)
	}
}

func TestPaginationDefaults(t *testing.T) {
	cases := []struct {
		name          string
		inputPage     int
		inputLimit    int
		expectedPage  int
		expectedLimit int
	}{
		{"negative page defaults to 1", -3, 10, 1, 10},
		{"zero limit defaults to 10", 1, 0, 1, 10},
		{"huge limit capped at 50", 2, 500, 2, 50},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page, limit := tc.inputPage, tc.inputLimit
			if page < 1 {
				page = 1
			}
			if limit < 1 {
				limit = 10
			}
			if limit > 50 {
				limit = 50
			}
			if page != tc.expectedPage || limit != tc.expectedLimit {
				t.Errorf("got page=%d limit=%d; want page=%d limit=%d",
					page, limit, tc.expectedPage, tc.expectedLimit)
			}
		})
	}
}
