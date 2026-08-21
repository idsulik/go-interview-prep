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
func UntilDone(ctx context.Context) error {
	// TODO: implement UntilDone
	return nil
}
