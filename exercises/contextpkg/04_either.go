package contextpkg

import "context"

// --- Task 04: Either ---------------------------------------------------------
// Level: hard | Type: implement
//
// Return a context that is done when a is done or b is done, whichever happens
// first, plus a function that makes the result done immediately.
//
// Requirements:
//   - cancelling a or b makes the result done; cancelling the result does not
//     cancel a or b
//   - if a or b is already done, the result is done without waiting
//   - the cancel function is safe to call more than once
//   - after the result is done, no goroutine started by Either is still running
func Either(a, b context.Context) (context.Context, context.CancelFunc) {
	// TODO: implement Either
	return nil, nil
}
