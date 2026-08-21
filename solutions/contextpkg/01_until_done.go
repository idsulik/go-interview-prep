package contextpkg

import "context"

// --- Task 01: UntilDone ------------------------------------------------------
// Level: easy | Type: implement
//
// Block until ctx is done, then return why. If it is already done, return
// immediately.
//
// Requirements:
//   - UntilDone on a cancelled ctx returns ctx.Err() without waiting
//   - UntilDone on a live ctx does not return until that ctx is done
//   - ctx is never nil
//
// Interview note: Done and Err are the whole API for "is it finished, and
// why?". A receive on Done is the wait; Err is the reason. select vs a bare
// receive is a follow-up when there is a second signal.
func UntilDone(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}
