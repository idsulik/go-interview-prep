package closures

// --- Task 07: Pair -----------------------------------------------------------
// Level: medium | Type: fix
//
// Pair returns an incrementer and a getter that share a counter starting at 0.
// After inc(), get() should see the new value. The implementation compiles,
// but get() stays at 0.
//
// Find the bug and fix it. Keep the signature.
func Pair() (inc func(), get func() int) {
	n := 0
	inc = func() {
		n++
	}
	cur := n
	get = func() int {
		return cur
	}
	return
}
