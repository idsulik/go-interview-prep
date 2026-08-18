package syncprim

// --- Task 03: Cache ----------------------------------------------------------
// Level: medium | Type: implement
//
// Implement a small concurrent map behind a sync.RWMutex.
//
// Requirements:
//   - NewCache returns a ready-to-use cache
//   - Get reports the value and whether the key is present
//   - Set stores a value, Delete removes one, Len reports the size
//   - Keys returns every key in ascending order
//   - readers must not block each other: many concurrent Get calls have to be
//     able to hold the read lock at the same time
//   - no data race: run `make test-race TOPIC=syncprim`
//
// Interview note: the follow-up is always "when is RWMutex actually faster than
// Mutex?" Know that RLock has more bookkeeping than Lock, so it only pays off
// when reads dominate and the critical section is not tiny.
type Cache struct {
	// TODO: add the fields you need
}

// NewCache returns an empty cache ready for use.
func NewCache() *Cache {
	// TODO: implement NewCache
	return nil
}

// Get returns the value stored for key and whether it was present.
func (c *Cache) Get(key string) (int, bool) {
	// TODO: implement Get
	return 0, false
}

// Set stores value under key, replacing any previous value.
func (c *Cache) Set(key string, value int) {
	// TODO: implement Set
}

// Delete removes key. Deleting a missing key is not an error.
func (c *Cache) Delete(key string) {
	// TODO: implement Delete
}

// Len returns the number of entries.
func (c *Cache) Len() int {
	// TODO: implement Len
	return 0
}

// Keys returns every key in ascending order.
func (c *Cache) Keys() []string {
	// TODO: implement Keys
	return nil
}
