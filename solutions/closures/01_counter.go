package closures

// --- Task 01: Counter --------------------------------------------------------
// Level: easy | Type: implement
//
// Return a function that yields 1, then 2, then 3, and so on, each time it is
// called.
//
// Requirements:
//   - the first call returns 1
//   - two results from Counter() count independently
//
// Interview note: the returned function closes over n. A second Counter()
// allocates a second n. That is the whole point of a closure.
func Counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}
