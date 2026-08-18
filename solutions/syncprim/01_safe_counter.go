package syncprim

import "sync"

// --- Task 01: SafeCounter ----------------------------------------------------
// Level: easy | Type: implement
//
// Implement a counter that any number of goroutines may use at the same time.
// Add the fields you need to the struct, then implement the four methods.
//
// Requirements:
//   - the zero value must be usable: var c SafeCounter; c.Inc() has to work
//   - Inc adds one, Add adds delta (which may be negative)
//   - Value returns the current count
//   - Reset sets the count to zero and returns the value it had before
//   - no data race: run `make test-race TOPIC=syncprim`
//   - do not copy the struct anywhere; the methods take a pointer receiver for a
//     reason
//
// Interview note: a mutex embedded as the first field and a pointer receiver is
// the standard Go shape. Be ready to explain why Value needs the lock too - not
// just the writers.
type SafeCounter struct {
	mu sync.Mutex
	n  int
}

// Inc adds one to the counter.
func (c *SafeCounter) Inc() {
	c.Add(1)
}

// Add adds delta to the counter. delta may be negative.
func (c *SafeCounter) Add(delta int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n += delta
}

// Value returns the current count.
//
// The lock matters here too: an unsynchronised read racing with a write is a
// data race even though it changes nothing.
func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// Reset sets the counter to zero and returns the value it had before.
func (c *SafeCounter) Reset() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	old := c.n
	c.n = 0
	return old
}
