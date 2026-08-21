package generics

// Number is the constraint Clamp accepts: integers and float64, including
// defined types whose underlying type is one of those.
type Number interface {
	~int | ~int64 | ~float64
}

// --- Task 05: Clamp ----------------------------------------------------------
// Level: medium | Type: implement
//
// Return v limited to [lo, hi]. Keep the Number constraint.
//
// Requirements:
//   - Clamp(5, 0, 10) is 5
//   - Clamp(-1, 0, 10) is 0
//   - Clamp(11, 0, 10) is 10
//   - works for int, int64, float64, and a defined type whose underlying type
//     is int
func Clamp[T Number](v, lo, hi T) T {
	// TODO: implement Clamp
	return v
}
