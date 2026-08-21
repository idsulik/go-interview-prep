package contextpkg

import "context"

// --- Task 06: Await ----------------------------------------------------------
// Level: easy | Type: fix
//
// Await should block until ctx is done and then return ctx.Err(). It compiles
// and even looks like it waits, but the test returns before anyone cancels.
//
// Find the bug and fix it. Keep the signature.
//
// Interview note: default in a select is "do not block". On a live context
// Done is not ready, so default wins and Await returns nil. Drop default and
// it waits.
func Await(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}
