package contextpkg

import (
	"context"
	"time"
)

// --- Task 02: Remaining ------------------------------------------------------
// Level: medium | Type: implement
//
// Report how long is left until ctx's deadline, and whether it has one.
//
// Requirements:
//   - no deadline: 0, false
//   - a deadline in the past: a duration <= 0, true
//   - a deadline in the future: a duration > 0, true
func Remaining(ctx context.Context) (time.Duration, bool) {
	// TODO: implement Remaining
	return 0, false
}
