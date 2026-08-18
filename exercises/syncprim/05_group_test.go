package syncprim

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func Test05_GroupComputesOncePerKey(t *testing.T) {
	g := NewGroup()
	if g == nil {
		t.Fatal("NewGroup returned nil")
	}

	var callsA, callsB atomic.Int64
	computeA := func() int { callsA.Add(1); return 1 }
	computeB := func() int { callsB.Add(1); return 2 }

	for i := 0; i < 5; i++ {
		if got := g.GetOrCompute("a", computeA); got != 1 {
			t.Fatalf("GetOrCompute(\"a\") = %d, want 1", got)
		}
		if got := g.GetOrCompute("b", computeB); got != 2 {
			t.Fatalf("GetOrCompute(\"b\") = %d, want 2", got)
		}
	}

	if got := callsA.Load(); got != 1 {
		t.Errorf("compute for key \"a\" ran %d times, want 1", got)
	}
	if got := callsB.Load(); got != 1 {
		t.Errorf("compute for key \"b\" ran %d times, want 1", got)
	}
}

func Test05_GroupIgnoresLaterComputeFunctions(t *testing.T) {
	g := NewGroup()

	if got := g.GetOrCompute("k", func() int { return 1 }); got != 1 {
		t.Fatalf("first GetOrCompute = %d, want 1", got)
	}
	if got := g.GetOrCompute("k", func() int { return 2 }); got != 1 {
		t.Errorf("second GetOrCompute = %d, want the cached 1: a computed key is never recomputed", got)
	}
}

func Test05_GroupUnderConcurrentUseOnOneKey(t *testing.T) {
	const goroutines = 100

	g := NewGroup()
	var calls atomic.Int64
	compute := func() int {
		calls.Add(1)
		time.Sleep(100 * time.Millisecond)
		return 5
	}

	results := make([]int, goroutines)
	var wg sync.WaitGroup
	start := make(chan struct{})

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i] = g.GetOrCompute("hot", compute)
		}()
	}

	close(start)
	runWithTimeout(t, 10*time.Second, "100 concurrent calls for one key", wg.Wait)

	if got := calls.Load(); got != 1 {
		t.Errorf("compute ran %d times for one key under %d concurrent callers, want exactly 1: "+
			"this is the thundering herd the pattern exists to prevent", got, goroutines)
	}
	for i, got := range results {
		if got != 5 {
			t.Fatalf("goroutine %d received %d, want 5", i, got)
		}
	}
}

func Test05_GroupDoesNotSerialiseDifferentKeys(t *testing.T) {
	const keys = 4

	g := NewGroup()
	var started atomic.Int64
	allStarted := make(chan struct{})

	compute := func() int {
		if started.Add(1) == keys {
			close(allStarted)
		}
		// Each key's compute waits for all the others to start. If the group holds
		// one lock across compute, they run one at a time and this never unblocks.
		select {
		case <-allStarted:
		case <-time.After(2 * time.Second):
		}
		return 1
	}

	var wg sync.WaitGroup
	for i := 0; i < keys; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			g.GetOrCompute(fmt.Sprintf("key-%d", i), compute)
		}()
	}

	runWithTimeout(t, 10*time.Second, "computing four different keys", wg.Wait)

	select {
	case <-allStarted:
	default:
		t.Error("the four keys were computed one after another: the lock is being held while compute runs, " +
			"so a slow key blocks every other key")
	}
}

func Test05_GroupUnderConcurrentUseOnManyKeys(t *testing.T) {
	const goroutines, each = 50, 40

	g := NewGroup()
	var calls atomic.Int64

	runWithTimeout(t, 15*time.Second, "hammering Group with many keys", func() {
		hammer(goroutines, each, func(_, i int) {
			key := fmt.Sprintf("key-%d", i)
			want := i * 10
			got := g.GetOrCompute(key, func() int {
				calls.Add(1)
				return want
			})
			if got != want {
				t.Errorf("GetOrCompute(%q) = %d, want %d", key, got, want)
			}
		})
	})

	if got := calls.Load(); got != each {
		t.Errorf("compute ran %d times for %d distinct keys, want %d", got, each, each)
	}
}
