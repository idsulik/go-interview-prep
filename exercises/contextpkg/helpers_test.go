package contextpkg

import (
	"runtime"
	"testing"
	"time"
)

// Shared test helpers for this topic. Nothing here reveals a solution.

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
		t.Fatalf("%s did not finish within %s: something is blocked forever", what, d)
	}
}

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
