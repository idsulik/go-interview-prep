package concurrency

import (
	"sync"
	"testing"
	"time"
)

func Test15_Kickoff(t *testing.T) {
	t.Run("single worker", func(t *testing.T) {
		var got []int
		runWithTimeout(t, 2*time.Second, "Kickoff(1)", func() {
			got = collectIDs(1)
		})
		if !equalInts(sortedInts(got), []int{0}) {
			t.Errorf("Kickoff(1) called fn with ids %v, want [0]", got)
		}
	})

	t.Run("several workers", func(t *testing.T) {
		var got []int
		runWithTimeout(t, 2*time.Second, "Kickoff(4)", func() {
			got = collectIDs(4)
		})
		if !equalInts(sortedInts(got), []int{0, 1, 2, 3}) {
			t.Errorf("Kickoff(4) called fn with ids %v, want [0 1 2 3] in any order", got)
		}
	})

	t.Run("zero and negative", func(t *testing.T) {
		runWithTimeout(t, 2*time.Second, "Kickoff(0)", func() {
			Kickoff(0, func(int) {
				t.Error("Kickoff(0) called fn; it must start nothing")
			})
			Kickoff(-3, func(int) {
				t.Error("Kickoff(-3) called fn; it must start nothing")
			})
		})
	})
}

func Test15_KickoffWaitsForEveryWorker(t *testing.T) {
	const n = 3
	started := make(chan int, n)
	release := make(chan struct{})

	done := make(chan struct{})
	go func() {
		defer close(done)
		Kickoff(n, func(id int) {
			started <- id
			<-release
		})
	}()

	seen := make([]int, 0, n)
	deadline := time.After(2 * time.Second)
	for i := 0; i < n; i++ {
		select {
		case id := <-started:
			seen = append(seen, id)
		case <-deadline:
			t.Fatalf("only %d of %d workers started: Kickoff is not releasing every waiter. started ids: %v",
				len(seen), n, seen)
		}
	}

	select {
	case <-done:
		t.Fatal("Kickoff returned before every fn finished: it must wait for the workers")
	case <-time.After(40 * time.Millisecond):
	}

	close(release)

	runWithTimeout(t, 2*time.Second, "Kickoff returning after workers finished", func() {
		<-done
	})
}

func Test15_KickoffDoesNotLeak(t *testing.T) {
	before, _ := waitForGoroutines(0)

	for i := 0; i < 20; i++ {
		runWithTimeout(t, 2*time.Second, "Kickoff", func() {
			Kickoff(5, func(int) {})
		})
	}

	if got, ok := waitForGoroutines(before); !ok {
		t.Errorf("goroutine count went from %d to %d after 20 calls: Kickoff's goroutines are still alive", before, got)
	}
}

func collectIDs(n int) []int {
	var mu sync.Mutex
	ids := make([]int, 0, n)
	Kickoff(n, func(id int) {
		mu.Lock()
		ids = append(ids, id)
		mu.Unlock()
	})
	return ids
}
