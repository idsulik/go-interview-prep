package maps

// --- Task 03: Intersect ------------------------------------------------------
// Level: medium | Type: implement
//
// a and b are sets: the value type carries no information, only the presence of
// a key does. Return a new set holding the keys present in both.
//
// Requirements:
//   - never return nil, even when the intersection is empty
//   - do not modify a or b
//   - iterate over the smaller set, so the work is O(min(len(a), len(b)))
//
// Interview note: map[string]struct{} is the idiomatic Go set because struct{}
// occupies no memory. Be ready to say why it beats map[string]bool.
func Intersect(a, b map[string]struct{}) map[string]struct{} {
	// Walk the smaller set and probe the larger one.
	small, large := a, b
	if len(b) < len(a) {
		small, large = b, a
	}

	out := make(map[string]struct{})
	for k := range small {
		if _, ok := large[k]; ok {
			out[k] = struct{}{}
		}
	}
	return out
}
