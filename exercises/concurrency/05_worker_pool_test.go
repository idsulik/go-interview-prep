package concurrency

import (
	"sync/atomic"
	"testing"
	"time"
)

func Test05_WorkerPool(t *testing.T) {
	square := func(n int) int { return n * n }

	tests := []struct {
		name    string
		jobs    []int
		workers int
		want    []int
	}{
		{"fewer workers than jobs", []int{1, 2, 3, 4, 5}, 2, []int{1, 4, 9, 16, 25}},
		{"one worker", []int{1, 2, 3}, 1, []int{1, 4, 9}},
		{"more workers than jobs", []int{2, 3}, 8, []int{4, 9}},
		{"zero workers behaves as one", []int{2, 3}, 0, []int{4, 9}},
		{"negative workers behaves as one", []int{2, 3}, -1, []int{4, 9}},
		{"empty jobs", nil, 4, nil},
		{"single job", []int{9}, 4, []int{81}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got []int
			runWithTimeout(t, 5*time.Second, "WorkerPool", func() {
				got = WorkerPool(tc.jobs, tc.workers, square)
			})
			if !equalInts(got, tc.want) {
				t.Errorf("WorkerPool(%v, %d, square) = %v, want %v", tc.jobs, tc.workers, got, tc.want)
			}
		})
	}
}

func Test05_WorkerPoolKeepsInputOrder(t *testing.T) {
	// The first job is by far the slowest, so anything that returns results in
	// completion order will put it last.
	jobs := []int{0, 1, 2, 3, 4, 5}
	f := func(n int) int {
		if n == 0 {
			time.Sleep(200 * time.Millisecond)
		}
		return n * 10
	}

	var got []int
	runWithTimeout(t, 5*time.Second, "WorkerPool", func() {
		got = WorkerPool(jobs, 3, f)
	})

	want := []int{0, 10, 20, 30, 40, 50}
	if !equalInts(got, want) {
		t.Errorf("WorkerPool = %v, want %v: results must follow the input order, not the completion order", got, want)
	}
}

func Test05_WorkerPoolRunsJobsConcurrently(t *testing.T) {
	const workers = 4

	var started atomic.Int64
	allStarted := make(chan struct{})

	f := func(n int) int {
		if started.Add(1) == workers {
			close(allStarted)
		}
		// Every job waits until all four are inside f at the same time. A
		// sequential implementation can never get here.
		select {
		case <-allStarted:
		case <-time.After(2 * time.Second):
		}
		return n
	}

	runWithTimeout(t, 6*time.Second, "WorkerPool", func() {
		_ = WorkerPool([]int{1, 2, 3, 4}, workers, f)
	})

	select {
	case <-allStarted:
	default:
		t.Errorf("with workers = %d and 4 jobs, the 4 calls to f never ran at the same time: "+
			"the jobs are being processed one after another", workers)
	}
}

func Test05_WorkerPoolRespectsTheWorkerLimit(t *testing.T) {
	const workers = 2

	var running, maxRunning atomic.Int64
	f := func(n int) int {
		now := running.Add(1)
		for {
			peak := maxRunning.Load()
			if now <= peak || maxRunning.CompareAndSwap(peak, now) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		running.Add(-1)
		return n
	}

	runWithTimeout(t, 10*time.Second, "WorkerPool", func() {
		_ = WorkerPool([]int{1, 2, 3, 4, 5, 6, 7, 8}, workers, f)
	})

	if peak := maxRunning.Load(); peak > workers {
		t.Errorf("%d calls to f ran at the same time, want at most %d", peak, workers)
	}
}

func Test05_WorkerPoolDoesNotLeak(t *testing.T) {
	before, _ := waitForGoroutines(0)

	for i := 0; i < 20; i++ {
		_ = WorkerPool([]int{1, 2, 3, 4, 5}, 3, func(n int) int { return n })
	}

	if got, ok := waitForGoroutines(before); !ok {
		t.Errorf("goroutine count went from %d to %d after 20 pool runs: the workers are not exiting", before, got)
	}
}
