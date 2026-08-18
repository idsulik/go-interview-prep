package maps

// --- Task 06: Index ----------------------------------------------------------
// Level: easy | Type: fix
//
// Index maps every distinct word to the position of its first occurrence. The
// code below compiles and even works for one specific input, but blows up for
// every other one.
//
// Find the bug and fix it. Keep the signature. Index(nil) must return an empty,
// non-nil map.
//
// Interview note: this is the difference between a declared map and an
// initialised one. Reading from the broken version works fine, which is exactly
// what makes the bug survive code review.
func Index(words []string) map[string]int {
	// The bug was `var out map[string]int`: that declares a nil map, which reads
	// fine but panics on the first write. make allocates the hash table.
	out := make(map[string]int, len(words))

	for i, w := range words {
		if _, ok := out[w]; ok {
			continue
		}
		out[w] = i
	}

	return out
}
