package generics

// --- Task 06: Last -----------------------------------------------------------
// Level: easy | Type: fix
//
// Last returns the last element of s, and whether one exists. Empty and nil
// are handled. The test fails on slices that have elements.
//
// Find the bug and fix it. Keep the signature.
//
// Interview note: the empty path was copied from First and left index 0 on
// the non-empty path. Last is s[len(s)-1].
func Last[T any](s []T) (T, bool) {
	if len(s) == 0 {
		var zero T
		return zero, false
	}
	return s[len(s)-1], true
}
