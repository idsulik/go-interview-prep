package syncprim

import "sync"

// --- Task 06: Tally ----------------------------------------------------------
// Level: easy | Type: fix
//
// Tally counts events reported by many goroutines at once. The code below is
// simple, readable, obviously correct - and wrong. Under concurrent use it loses
// increments, and the race detector has a lot to say about it:
//
//	make test-race TOPIC=syncprim
//
// Fix it. Keep the type name and the method set, and keep the zero value usable.
//
// Interview note: n++ is three machine operations - load, add, store - and two
// goroutines can interleave them so that one increment vanishes. This is the
// canonical Go data race, and "how would you find this in a codebase?" has one
// right answer: the race detector, in CI.
type Tally struct {
	mu sync.Mutex
	n  int
}

// Inc adds one to the tally.
//
// The bug was a bare n++ from many goroutines. It compiles to a load, an add and
// a store, and two goroutines interleaving those three steps lose an increment.
func (t *Tally) Inc() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.n++
}

// Value returns the current tally.
func (t *Tally) Value() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.n
}
