package generics

// --- Task 07: Reverse --------------------------------------------------------
// Level: medium | Type: fix
//
// Reverse returns the elements of s in reverse order. The values look right,
// but the test fails: changing the result also changes s.
//
// Find the bug and fix it. Keep the signature.
//
// Interview note: the loop reversed s in place and returned it. A slice
// header copy is not a copy of the array. Allocate, then fill.
func Reverse[T any](s []T) []T {
	if s == nil {
		return nil
	}
	out := make([]T, len(s))
	for i := range s {
		out[len(s)-1-i] = s[i]
	}
	return out
}
