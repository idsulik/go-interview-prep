package closures

// --- Task 05: Apply ----------------------------------------------------------
// Level: medium | Type: implement
//
// Apply each step to x in order, first to last, and return the result.
//
// Requirements:
//   - Apply(x) is x
//   - a nil step is skipped
//
// Interview note: this is just a fold. The follow-up is the difference
// between Apply(x, f, g) and Compose(g, f)(x) - same result, different shape.
func Apply(x int, steps ...func(int) int) int {
	for _, s := range steps {
		if s != nil {
			x = s(x)
		}
	}
	return x
}
