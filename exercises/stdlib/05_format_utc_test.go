package stdlib

import (
	"testing"
	"time"
)

func Test05_FormatUTC(t *testing.T) {
	utc := time.Date(1990, 7, 1, 0, 0, 0, 0, time.UTC)
	est := time.FixedZone("EST", -5*3600)
	same := utc.In(est)

	tests := []struct {
		name string
		t    time.Time
		want string
	}{
		{"utc", utc, "1990-07-01T00:00:00Z"},
		{"same instant other zone", same, "1990-07-01T00:00:00Z"},
		{"afternoon", time.Date(2020, 1, 2, 15, 4, 5, 0, time.UTC), "2020-01-02T15:04:05Z"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatUTC(tc.t)
			if got != tc.want {
				t.Errorf("FormatUTC(%v) = %q, want %q", tc.t, got, tc.want)
			}
		})
	}
}
