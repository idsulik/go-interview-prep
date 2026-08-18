package syncprim

import (
	"sync"
	"sync/atomic"
)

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
	once    sync.Once
	compute func() int
	value   int
	done    atomic.Bool
}

// NewLazy returns a Lazy that will call compute on first use.
func NewLazy(compute func() int) *Lazy {
	return &Lazy{compute: compute}
}

// Get returns the computed value, computing it on the first call.
//
// Reading l.value after Do is safe without a lock: Once guarantees that
// everything the function wrote happens-before every Do call returns.
func (l *Lazy) Get() int {
	l.once.Do(func() {
		l.value = l.compute()
		l.done.Store(true)
	})
	return l.value
}

// Done reports whether the value has been computed, without computing it.
//
// A plain bool field would be a data race against the write inside Do, so the
// flag is atomic.
func (l *Lazy) Done() bool {
	return l.done.Load()
}
