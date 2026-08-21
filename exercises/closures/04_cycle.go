package closures

// --- Task 04: Cycle ----------------------------------------------------------
// Level: hard | Type: implement
//
// Return a function that yields the next value from vals each time it is
// called, wrapping around to the start after the last one.
//
// Requirements:
//   - Cycle(1, 2, 3) yields 1, then 2, then 3, then 1, ...
//   - Cycle() yields 0 on every call
//   - two results from Cycle(...) cycle independently
func Cycle(vals ...int) func() int {
	// TODO: implement Cycle
	return nil
}
