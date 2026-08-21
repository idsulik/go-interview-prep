package closures

// --- Task 06: Finish ---------------------------------------------------------
// Level: easy | Type: fix
//
// Finish should return n+1. The implementation below compiles and looks like
// it increments, but the test still sees n.
//
// Find the bug and fix it. Keep the signature.
func Finish(n int) int {
	defer func() { n++ }()
	return n
}
