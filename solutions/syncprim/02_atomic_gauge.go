package syncprim

import "sync/atomic"

// --- Task 02: AtomicGauge ----------------------------------------------------
// Level: easy | Type: implement
//
// Implement the same idea as task 01, but with the atomic package instead of a
// mutex. No mutex is allowed in this one.
//
// Requirements:
//   - the zero value must be usable
//   - Add returns the new value, the way atomic operations do
//   - Load returns the current value
//   - SetIfGreater stores v only when v is greater than the current value, and
//     reports whether it stored anything. It must be correct even when several
//     goroutines call it at the same time with different values.
//   - no mutex; use sync/atomic
//   - no data race: run `make test-race TOPIC=syncprim`
//
// Interview note: SetIfGreater is the interesting one. A load followed by a store
// is not atomic - another goroutine can slip in between. The pattern you want is
// a compare-and-swap retry loop, and being able to write one from memory is the
// point of the exercise.
type AtomicGauge struct {
	v atomic.Int64
}

// Add adds delta and returns the new value.
func (g *AtomicGauge) Add(delta int64) int64 {
	return g.v.Add(delta)
}

// Load returns the current value.
func (g *AtomicGauge) Load() int64 {
	return g.v.Load()
}

// SetIfGreater stores v if it is greater than the current value and reports
// whether it stored anything.
//
// Load-then-store would be wrong: another goroutine can store a larger value in
// between, and this one would overwrite it. CompareAndSwap only succeeds if
// nothing changed since the load, so a failed swap simply means "look again".
func (g *AtomicGauge) SetIfGreater(v int64) bool {
	for {
		current := g.v.Load()
		if v <= current {
			return false
		}
		if g.v.CompareAndSwap(current, v) {
			return true
		}
	}
}
