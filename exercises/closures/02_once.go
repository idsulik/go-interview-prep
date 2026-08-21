package closures

// --- Task 02: Once -----------------------------------------------------------
// Level: medium | Type: implement
//
// Return a function that calls f the first time it is invoked and, on every
// later call, returns that same result without calling f again.
//
// Requirements:
//   - the first call runs f and returns what f returned
//   - later calls return that value and do not run f
//   - Once(nil) returns a function that yields 0 and does not panic
func Once(f func() int) func() int {
	// TODO: implement Once
	return nil
}
