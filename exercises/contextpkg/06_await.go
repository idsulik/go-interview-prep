package contextpkg

import "context"

// --- Task 06: Await ----------------------------------------------------------
// Level: easy | Type: fix
//
// Await should block until ctx is done and then return ctx.Err(). It compiles
// and even looks like it waits, but the test returns before anyone cancels.
//
// Find the bug and fix it. Keep the signature.
func Await(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
