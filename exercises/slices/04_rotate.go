package slices

// --- Task 04: Rotate ---------------------------------------------------------
// Level: hard | Type: implement
//
// Rotate s left by k positions, in place. After Rotate(s, 1) the element that
// was at index 1 sits at index 0 and the old first element moves to the end.
//
// Requirements:
//   - O(1) extra space: no temporary slice, no allocations
//   - O(n) time
//   - k may be larger than len(s), and may be negative (a negative k rotates
//     right)
//   - an empty or single-element slice is left alone
//
// Interview note: the trick is the triple reversal. Reverse the whole slice,
// then reverse each of the two parts. Interviewers ask this to see whether you
// reach for an O(n) scratch buffer or for the in-place identity.
func Rotate(s []int, k int) {
	// TODO: implement Rotate
}
