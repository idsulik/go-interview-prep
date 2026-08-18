package slices

// --- Task 06: Clone ----------------------------------------------------------
// Level: easy | Type: fix
//
// Clone should return an independent copy of s: mutating the copy must never be
// visible through s, and vice versa. The implementation below looks reasonable
// and compiles, but the test fails.
//
// Find the bug and fix it. Keep the signature, and keep Clone(nil) == nil.
//
// Interview note: this is the single most common slice mistake in real code. A
// slice expression produces a new header pointing at the same array; it copies
// nothing.
func Clone(s []int) []int {
	if s == nil {
		return nil
	}
	// The bug was `return s[:]`: a slice expression makes a new header over the
	// same array, so it copies nothing. A real copy needs new storage.
	out := make([]int, len(s))
	copy(out, s)
	return out
}
