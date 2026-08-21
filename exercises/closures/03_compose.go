package closures

// --- Task 03: Compose --------------------------------------------------------
// Level: medium | Type: implement
//
// Return a function that applies g, then f: Compose(f, g)(x) is f(g(x)).
//
// Requirements:
//   - a nil function is skipped (treated as "return the input")
//   - Compose(nil, nil)(x) is x
func Compose(f, g func(int) int) func(int) int {
	// TODO: implement Compose
	return nil
}
