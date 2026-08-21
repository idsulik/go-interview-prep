package closures

// --- Task 06: Finish ---------------------------------------------------------
// Level: easy | Type: fix
//
// Finish should return n+1. The implementation below compiles and looks like
// it increments, but the test still sees n.
//
// Find the bug and fix it. Keep the signature.
//
// Interview note: return copies the value first; then the defer mutates a
// parameter that is about to disappear. A named result is assigned before
// defers run, and defers can still change it.
func Finish(n int) (out int) {
	out = n
	defer func() { out++ }()
	return
}
