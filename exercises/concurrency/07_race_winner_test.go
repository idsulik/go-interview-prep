package concurrency

import (
	"testing"
	"time"
)

func Test07_RaceWinner(t *testing.T) {
	t.Run("returns one of the names", func(t *testing.T) {
		names := []string{"a", "b", "c"}

		var got string
		runWithTimeout(t, 2*time.Second, "RaceWinner", func() {
			got = RaceWinner(names)
		})

		found := false
		for _, n := range names {
			if got == n {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("RaceWinner returned %q, which is not one of %v", got, names)
		}
	})

	t.Run("single name", func(t *testing.T) {
		var got string
		runWithTimeout(t, 2*time.Second, "RaceWinner", func() {
			got = RaceWinner([]string{"only"})
		})
		if got != "only" {
			t.Errorf("RaceWinner = %q, want %q", got, "only")
		}
	})

	t.Run("empty input", func(t *testing.T) {
		runWithTimeout(t, 2*time.Second, "RaceWinner on empty input", func() {
			if got := RaceWinner(nil); got != "" {
				t.Errorf("RaceWinner(nil) = %q, want the empty string", got)
			}
		})
	})
}

func Test07_RaceWinnerDoesNotLeakGoroutines(t *testing.T) {
	before, _ := waitForGoroutines(0)

	names := make([]string, 50)
	for i := range names {
		names[i] = "runner"
	}

	for i := 0; i < 10; i++ {
		if got := RaceWinner(names); got != "runner" {
			t.Fatalf("RaceWinner = %q, want %q", got, "runner")
		}
	}

	got, ok := waitForGoroutines(before)
	if !ok {
		t.Errorf("goroutine count went from %d to %d after 10 calls with 50 names each: "+
			"every goroutine except the winner is still blocked on its send", before, got)
	}
}
