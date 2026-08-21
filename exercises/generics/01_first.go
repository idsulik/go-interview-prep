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
func First[T any](s []T) (T, bool) {
	// TODO: implement First
	var zero T
	return zero, false
}
