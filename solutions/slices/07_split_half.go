package slices

// --- Task 07: SplitHalf ------------------------------------------------------
// Level: medium | Type: fix
//
// SplitHalf splits s into a first and a second half without copying elements:
// both results are subslices of s. For an odd length the extra element belongs
// to the second half.
//
// Returning subslices is intentional and must stay that way. The bug is that
// appending to the first half silently overwrites the beginning of the second
// half. Fix it so that an append to the first result cannot corrupt the second.
//
// Keep the signature, and keep both results as views into s (no copying).
//
// Interview note: this is why library functions that hand out a subslice of
// internal storage use a three-index slice expression. Look up what the third
// index does.
func SplitHalf(s []int) (first, second []int) {
	n := len(s) / 2
	// The bug was `return s[:n], s[n:]`: the first half kept the spare capacity
	// of the whole array, so appending to it wrote over the second half. The
	// third index caps the first half at its own length.
	return s[:n:n], s[n:]
}
