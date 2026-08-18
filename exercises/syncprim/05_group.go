package syncprim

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
	// TODO: add the fields you need
}

// NewGroup returns an empty group ready for use.
func NewGroup() *Group {
	// TODO: implement NewGroup
	return nil
}

// GetOrCompute returns the value for key, calling compute only if this key has
// never been computed before.
func (g *Group) GetOrCompute(key string, compute func() int) int {
	// TODO: implement GetOrCompute
	return 0
}
