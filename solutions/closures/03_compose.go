package closures

// --- Task 03: Compose --------------------------------------------------------
// Level: medium | Type: implement
//
// Return a function that applies g, then f: Compose(f, g)(x) is f(g(x)).
//
// Requirements:
//   - a nil function is skipped (treated as "return the input")
//   - Compose(nil, nil)(x) is x
//
// Interview note: Compose itself only builds the function. The captures of f
// and g are read later, when that function runs.
func Compose(f, g func(int) int) func(int) int {
	return func(x int) int {
		if g != nil {
			x = g(x)
		}
		if f != nil {
			x = f(x)
		}
		return x
	}
}
