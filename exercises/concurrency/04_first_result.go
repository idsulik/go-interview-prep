package concurrency

// --- Task 04: FirstResult ----------------------------------------------------
// Level: medium | Type: implement
//
// Run every function concurrently and return the result of whichever finishes
// first. The slower ones keep running - you cannot stop them - but they must not
// be left blocked forever.
//
// Requirements:
//   - return as soon as the first function returns; do not wait for the rest
//   - no goroutine may stay blocked after every function has returned: give the
//     channel enough room for all of them
//   - an empty or nil slice returns the empty string
func FirstResult(fns []func() string) string {
	// TODO: implement FirstResult
	return ""
}
