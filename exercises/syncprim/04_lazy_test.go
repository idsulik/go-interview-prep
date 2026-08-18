package syncprim

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func Test04_LazyDoesNotComputeUpFront(t *testing.T) {
	var calls atomic.Int64
	l := NewLazy(func() int {
		calls.Add(1)
		return 7
	})
	if l == nil {
		t.Fatal("NewLazy returned nil")
	}

	if got := calls.Load(); got != 0 {
		t.Errorf("compute was called %d time(s) by NewLazy, want 0", got)
	}
	if l.Done() {
		t.Error("Done reported true before the first Get")
	}
	if got := calls.Load(); got != 0 {
		t.Error("Done triggered the computation; it must only report the state")
	}

	if got := l.Get(); got != 7 {
		t.Errorf("Get = %d, want 7", got)
	}
	if !l.Done() {
		t.Error("Done reported false after Get")
	}
}

func Test04_LazyComputesOnlyOnce(t *testing.T) {
	var calls atomic.Int64
	l := NewLazy(func() int {
		calls.Add(1)
		return 42
	})

	for i := 0; i < 10; i++ {
		if got := l.Get(); got != 42 {
			t.Fatalf("Get call %d = %d, want 42", i, got)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("compute ran %d times, want exactly 1", got)
	}
}

func Test04_LazyUnderConcurrentUse(t *testing.T) {
	const goroutines = 100

	var calls atomic.Int64
	l := NewLazy(func() int {
		calls.Add(1)
		// Slow enough that many goroutines are certain to arrive while it runs.
		time.Sleep(100 * time.Millisecond)
		return 99
	})

	results := make([]int, goroutines)
	var wg sync.WaitGroup
	start := make(chan struct{})

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i] = l.Get()
		}()
	}

	close(start)
	runWithTimeout(t, 10*time.Second, "100 concurrent Get calls", wg.Wait)

	if got := calls.Load(); got != 1 {
		t.Errorf("compute ran %d times under %d concurrent Get calls, want exactly 1", got, goroutines)
	}
	for i, got := range results {
		if got != 99 {
			t.Fatalf("goroutine %d received %d, want 99: callers that arrive during the computation must wait for it", i, got)
		}
	}
}
