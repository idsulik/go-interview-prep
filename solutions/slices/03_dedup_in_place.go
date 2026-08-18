package slices

// --- Task 03: DedupInPlace ---------------------------------------------------
// Level: medium | Type: implement
//
// s is sorted in ascending order. Remove consecutive duplicates in place and
// return the truncated slice, so that every value appears exactly once.
//
// Requirements:
//   - O(n) time, O(1) extra space
//   - zero allocations: reuse the existing backing array
//   - a nil or single-element slice is returned unchanged
//
// Interview note: this checks whether you understand that a slice header is a
// value you can shrink while the backing array stays where it is. The
// two-pointer write/read walk is the expected solution.
func DedupInPlace(s []int) []int {
	if len(s) < 2 {
		return s
	}

	write := 1
	for read := 1; read < len(s); read++ {
		if s[read] != s[write-1] {
			s[write] = s[read]
			write++
		}
	}
	return s[:write]
}
