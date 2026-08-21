package generics

// --- Task 02: Filter ---------------------------------------------------------
// Level: medium | Type: implement
//
// Return the elements of s for which keep returns true, in order.
//
// Requirements:
//   - nil or empty s returns an empty, non-nil slice
//   - a nil keep keeps nothing
//   - never return nil
//   - s is unchanged
//
// Interview note: a new slice, not an in-place compact. The follow-up is
// converting in place vs allocating, and why keep == nil must not panic.
func Filter[T any](s []T, keep func(T) bool) []T {
	out := make([]T, 0, len(s))
	if keep == nil {
		return out
	}
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}
