package generics

// --- Task 03: Convert --------------------------------------------------------
// Level: medium | Type: implement
//
// Return a new slice by applying f to every element of s, in order.
//
// Requirements:
//   - Convert([]int{1, 2}, f) is ["1" "2"] when f maps each int to its decimal string
//   - nil or empty s returns an empty, non-nil slice
//   - never return nil
//   - s is unchanged
func Convert[T, U any](s []T, f func(T) U) []U {
	// TODO: implement Convert
	return nil
}
