package stdlib

import "time"

// --- Task 05: FormatUTC ------------------------------------------------------
// Level: medium | Type: implement
//
// Format t as a UTC timestamp of the form 1990-07-01T00:00:00Z.
//
// Requirements:
//   - FormatUTC(time.Date(1990, 7, 1, 0, 0, 0, 0, time.UTC)) is "1990-07-01T00:00:00Z"
//   - a time that is the same instant in another location formats identically
//
// Interview note: time.Time stores an instant plus a Location. Format uses the
// location, so you have to convert to UTC first. The layout is the reference
// time Mon Jan 2 15:04:05 MST 2006 - not YYYY-MM-DD.
func FormatUTC(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05Z")
}
