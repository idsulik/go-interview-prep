package slices

// --- Task 05: Merge ----------------------------------------------------------
// Level: medium | Type: implement
//
// a and b are each sorted in ascending order. Return a new sorted slice holding
// every element of both, duplicates included.
//
// Requirements:
//   - exactly one allocation: size the result up front, then fill it
//   - O(len(a)+len(b)) time; do not concatenate and sort
//   - a and b must not be modified
//   - merging two empty slices returns an empty, non-nil slice
//
// Interview note: "exactly one allocation" is the interesting constraint.
// Appending to a nil slice would reallocate as it grows; make([]int, 0, n)
// allocates once and never grows.
func Merge(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b)) // the one and only allocation

	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			out = append(out, a[i])
			i++
			continue
		}
		out = append(out, b[j])
		j++
	}
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)

	return out
}
