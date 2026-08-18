package concurrency

import (
	"runtime"
	"sort"
	"testing"
	"time"
)

// Shared test helpers for this topic. Nothing here reveals a solution.

// runWithTimeout runs f in its own goroutine and fails the test if f has not
// returned within d. Concurrency bugs usually show up as "nothing happens", and
// a test that hangs tells you much less than one that says why.
func runWithTimeout(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()

	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s did not finish within %s: something is blocked forever. "+
			"The usual causes are a channel that is never closed, or a send with no receiver left.", what, d)
	}
}

// collectWithTimeout drains ch until it is closed and returns everything it
// yielded, failing the test if the channel is never closed.
func collectWithTimeout(t *testing.T, d time.Duration, what string, ch <-chan int) []int {
	t.Helper()

	if ch == nil {
		t.Fatalf("%s returned a nil channel: receiving from nil blocks forever", what)
	}

	var out []int
	runWithTimeout(t, d, what, func() {
		for v := range ch {
			out = append(out, v)
		}
	})
	return out
}

// waitForGoroutines waits for the goroutine count to drop back to at most want,
// which takes a moment because a goroutine that has just returned is not
// unregistered instantly. It reports whether that happened.
func waitForGoroutines(want int) (int, bool) {
	got := runtime.NumGoroutine()
	for i := 0; i < 100; i++ {
		if got <= want {
			return got, true
		}
		time.Sleep(10 * time.Millisecond)
		runtime.Gosched()
		got = runtime.NumGoroutine()
	}
	return got, false
}

func sortedInts(s []int) []int {
	out := append([]int(nil), s...)
	sort.Ints(out)
	return out
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
