package maps

import "sort"

// --- Task 02: SortedKeys -----------------------------------------------------
// Level: easy | Type: implement
//
// Return the keys of m in ascending order.
//
// Requirements:
//   - a nil or empty map returns a slice of length 0
//   - size the result slice up front: you already know how many keys there are
//
// Interview note: Go randomises map iteration order on purpose, so any code
// that needs a stable order has to sort. This is the most common helper in real
// Go code, and interviewers use it to check that you know len works on a nil map
// and that ranging a nil map is legal.
func SortedKeys(m map[string]int) []string {
	// len and range both work on a nil map, so no special case is needed.
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
