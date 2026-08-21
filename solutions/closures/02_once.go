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
//
// Interview note: done and v live in the closure, not in Once's stack frame
// after Once returns. This is not sync.Once: no mutex is required here.
func Once(f func() int) func() int {
	var (
		done bool
		v    int
	)
	return func() int {
		if !done {
			if f != nil {
				v = f()
			}
			done = true
		}
		return v
	}
}
