package syncprim

// --- Task 04: Lazy -----------------------------------------------------------
// Level: medium | Type: implement
//
// Lazy computes a value the first time it is asked for and remembers it. Any
// number of goroutines may call Get concurrently.
//
// Requirements:
//   - NewLazy stores the function but must not call it
//   - the function runs exactly once, no matter how many goroutines call Get
//   - every caller gets the same value, and callers that arrive while the
//     function is still running wait for it rather than starting their own
//   - Done reports whether the value has been computed yet, without triggering
//     the computation
//   - no data race: run `make test-race TOPIC=syncprim`
//
// Interview note: sync.Once is the answer, and the reason it beats a
// "if !done { compute() }" check is that Once also gives you the happens-before
// guarantee, so every caller is guaranteed to see the fully written value.
type Lazy struct {
	// TODO: add the fields you need
}

// NewLazy returns a Lazy that will call compute on first use.
func NewLazy(compute func() int) *Lazy {
	// TODO: implement NewLazy
	return nil
}

// Get returns the computed value, computing it on the first call.
func (l *Lazy) Get() int {
	// TODO: implement Get
	return 0
}

// Done reports whether the value has been computed, without computing it.
func (l *Lazy) Done() bool {
	// TODO: implement Done
	return false
}
