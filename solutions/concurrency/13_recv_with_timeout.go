package concurrency

import "time"

// --- Task 13: RecvWithTimeout ------------------------------------------------
// Level: easy | Type: implement
//
// Receive one value from ch, but give up if it does not arrive within d.
//
// Requirements:
//   - if a value arrives in time, return it and true
//   - if d elapses with no value, return 0 and false
//   - do not return before a value or the timeout: a non-blocking receive that
//     always fails when the channel is empty is not enough
//   - ch is never nil and never closed; d is always greater than zero
//
// Interview note: this is select with a timer, not select with default. default
// makes TryRecv: it never waits. time.After is fine here because we return
// either way; inside a loop, use time.NewTimer and Stop the loser so you do
// not pile up timers.
func RecvWithTimeout(ch <-chan int, d time.Duration) (int, bool) {
	select {
	case v := <-ch:
		return v, true
	case <-time.After(d):
		return 0, false
	}
}
