package concurrency

import (
	"testing"
	"time"
)

func Test04_FirstResult(t *testing.T) {
	t.Run("returns the fastest result", func(t *testing.T) {
		fns := []func() string{
			func() string { time.Sleep(300 * time.Millisecond); return "slow" },
			func() string { return "fast" },
			func() string { time.Sleep(300 * time.Millisecond); return "also slow" },
		}

		var got string
		runWithTimeout(t, 2*time.Second, "FirstResult", func() {
			got = FirstResult(fns)
		})
		if got != "fast" {
			t.Errorf("FirstResult = %q, want %q", got, "fast")
		}
	})

	t.Run("does not wait for the slow ones", func(t *testing.T) {
		fns := []func() string{
			func() string { time.Sleep(2 * time.Second); return "slow" },
			func() string { return "fast" },
		}

		start := time.Now()
		var got string
		runWithTimeout(t, 3*time.Second, "FirstResult", func() {
			got = FirstResult(fns)
		})
		elapsed := time.Since(start)

		if got != "fast" {
			t.Errorf("FirstResult = %q, want %q", got, "fast")
		}
		if elapsed > time.Second {
			t.Errorf("FirstResult took %s, want well under a second: it is waiting for the slow function", elapsed)
		}
	})

	t.Run("single function", func(t *testing.T) {
		var got string
		runWithTimeout(t, 2*time.Second, "FirstResult", func() {
			got = FirstResult([]func() string{func() string { return "only" }})
		})
		if got != "only" {
			t.Errorf("FirstResult = %q, want %q", got, "only")
		}
	})

	t.Run("empty and nil input", func(t *testing.T) {
		runWithTimeout(t, 2*time.Second, "FirstResult on empty input", func() {
			if got := FirstResult(nil); got != "" {
				t.Errorf("FirstResult(nil) = %q, want the empty string", got)
			}
			if got := FirstResult([]func() string{}); got != "" {
				t.Errorf("FirstResult(empty) = %q, want the empty string", got)
			}
		})
	})
}

func Test04_FirstResultDoesNotLeaveGoroutinesBlocked(t *testing.T) {
	before, _ := waitForGoroutines(0)

	done := make(chan struct{})
	fns := []func() string{
		func() string { return "winner" },
		func() string { <-done; return "loser 1" },
		func() string { <-done; return "loser 2" },
		func() string { <-done; return "loser 3" },
	}

	if got := FirstResult(fns); got != "winner" {
		t.Fatalf("FirstResult = %q, want %q", got, "winner")
	}

	// Let the losers finish their work. Their sends must not block afterwards.
	close(done)

	if got, ok := waitForGoroutines(before); !ok {
		t.Errorf("goroutine count went from %d to %d after every function returned: "+
			"the losing goroutines are stuck on a send nobody will receive", before, got)
	}
}
