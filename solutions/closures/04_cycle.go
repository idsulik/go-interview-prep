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
//
// Interview note: the index lives in the closure. Empty input cannot use
// modulo; a dedicated always-zero function avoids a divide by zero.
func Cycle(vals ...int) func() int {
	if len(vals) == 0 {
		return func() int { return 0 }
	}
	i := 0
	return func() int {
		v := vals[i]
		i++
		if i == len(vals) {
			i = 0
		}
		return v
	}
}
