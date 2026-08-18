package syncprim

import "sync"

// --- Task 05: Group ----------------------------------------------------------
// Level: hard | Type: implement
//
// Group is a per-key version of task 04: a cache that computes each key's value
// at most once, however many goroutines ask for it at the same time. This is the
// core of the "single flight" pattern used to stop a cache miss from turning into
// a thundering herd of identical requests.
//
// Requirements:
//   - compute runs at most once per key, ever, even under heavy concurrent load
//   - concurrent callers for the same key all receive that one value; callers
//     that arrive while it is being computed wait for it
//   - different keys must not block each other: a slow compute for key "a" may
//     not delay a caller asking for key "b"
//   - no data race: run `make test-race TOPIC=syncprim`
//
// Interview note: the trap is holding the map's lock while compute runs. That
// makes the code correct and serial - and the interviewer will ask why key "b"
// waited for key "a". The fix is to hold the lock only long enough to find or
// create a per-key entry, then do the slow work outside it.
type Group struct {
	mu      sync.Mutex
	entries map[string]*groupEntry
}

// groupEntry holds one key's value and the Once that fills it in.
type groupEntry struct {
	once  sync.Once
	value int
}

// NewGroup returns an empty group ready for use.
func NewGroup() *Group {
	return &Group{entries: make(map[string]*groupEntry)}
}

// GetOrCompute returns the value for key, calling compute only if this key has
// never been computed before.
func (g *Group) GetOrCompute(key string, compute func() int) int {
	// The shared lock is held only long enough to find or create the entry. It is
	// deliberately released before compute runs, so a slow key cannot block any
	// other key.
	g.mu.Lock()
	e, ok := g.entries[key]
	if !ok {
		e = &groupEntry{}
		g.entries[key] = e
	}
	g.mu.Unlock()

	// Per-key serialisation: the first caller computes, everyone else waits here
	// and then reads the value the Once published.
	e.once.Do(func() {
		e.value = compute()
	})

	return e.value
}
