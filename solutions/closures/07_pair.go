package closures

// --- Task 07: Pair -----------------------------------------------------------
// Level: medium | Type: fix
//
// Pair returns an incrementer and a getter that share a counter starting at 0.
// After inc(), get() should see the new value. The implementation compiles,
// but get() stays at 0.
//
// Find the bug and fix it. Keep the signature.
//
// Interview note: cur := n copies the integer. Two closures share a variable
// only when they refer to the same one, not a snapshot of its value.
func Pair() (inc func(), get func() int) {
	n := 0
	inc = func() {
		n++
	}
	get = func() int {
		return n
	}
	return
}
