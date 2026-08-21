package generics

// --- Task 07: Reverse --------------------------------------------------------
// Level: medium | Type: fix
//
// Reverse returns the elements of s in reverse order. The values look right,
// but the test fails: changing the result also changes s.
//
// Find the bug and fix it. Keep the signature.
func Reverse[T any](s []T) []T {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	return s
}
