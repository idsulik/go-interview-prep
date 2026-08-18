package slices

// --- Task 01: RemoveAt -------------------------------------------------------
// Level: easy | Type: implement
//
// Remove the element at index i, preserving the order of the remaining
// elements, and return the shortened slice.
//
// Requirements:
//   - modify s in place: reuse its backing array, do not allocate a new slice
//   - if i is out of range, return s unchanged
//
// Interview note: the classic follow-up is "what happens to the element that
// used to sit at the end?" Removing shortens the slice but leaves the backing
// array untouched, which matters when the elements are pointers.
func RemoveAt(s []int, i int) []int {
	if i < 0 || i >= len(s) {
		return s
	}
	copy(s[i:], s[i+1:])
	return s[:len(s)-1]
}
