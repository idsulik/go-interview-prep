package generics

// --- Task 01: First ----------------------------------------------------------
// Level: easy | Type: implement
//
// Return the first element of s, and whether one exists.
//
// Requirements:
//   - First([]int{7, 8}) is 7, true
//   - First([]string{"a"}) is "a", true
//   - nil or empty: the zero value of the element type, false
//
// Interview note: the zero value of T is `var zero T`. Interviewers then ask
// how you would write Last, and whether T needs comparable.
func First[T any](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	return s[0], true
}
