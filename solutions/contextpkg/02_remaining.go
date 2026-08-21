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
//
// Interview note: Deadline is on the interface, not a field. Background and
// TODO have none; WithTimeout / WithDeadline do. time.Until is just now
// subtracted from that instant.
func Remaining(ctx context.Context) (time.Duration, bool) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return 0, false
	}
	return time.Until(deadline), true
}
