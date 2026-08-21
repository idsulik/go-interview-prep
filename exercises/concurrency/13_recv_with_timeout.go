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
func RecvWithTimeout(ch <-chan int, d time.Duration) (int, bool) {
	// TODO: implement RecvWithTimeout
	return 0, false
}
