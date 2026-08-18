package syncprim

import (
	"sort"
	"sync"
)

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
	mu      sync.RWMutex
	entries map[string]int
}

// NewCache returns an empty cache ready for use.
func NewCache() *Cache {
	return &Cache{entries: make(map[string]int)}
}

// Get returns the value stored for key and whether it was present.
//
// RLock, not Lock: any number of readers may hold it at the same time, and they
// only block while a writer holds the write lock.
func (c *Cache) Get(key string) (int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.entries[key]
	return v, ok
}

// Set stores value under key, replacing any previous value.
func (c *Cache) Set(key string, value int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = value
}

// Delete removes key. Deleting a missing key is not an error.
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, key)
}

// Len returns the number of entries.
func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

// Keys returns every key in ascending order.
func (c *Cache) Keys() []string {
	c.mu.RLock()
	keys := make([]string, 0, len(c.entries))
	for k := range c.entries {
		keys = append(keys, k)
	}
	c.mu.RUnlock()

	// Sorting happens outside the lock: it does not touch shared state, so there
	// is no reason to make other goroutines wait for it.
	sort.Strings(keys)
	return keys
}
