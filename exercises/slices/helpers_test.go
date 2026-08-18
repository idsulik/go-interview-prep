package slices

// Shared test helpers for this topic. Nothing here reveals a solution.

// equalInts compares two int slices element by element and treats nil and empty
// as equal. Tests that care about the nil/empty distinction check it directly.
func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// sharesBackingArray reports whether a and b point into the same array. Both
// must be non-empty.
func sharesBackingArray(a, b []int) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	return &a[0] == &b[0]
}
