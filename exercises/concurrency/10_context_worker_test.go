package concurrency

import (
	"context"
	"testing"
	"time"
)

func Test10_ContextWorkerDrainsAClosedChannel(t *testing.T) {
	tests := []struct {
		name string
		vals []int
	}{
		{"several values", []int{1, 2, 3}},
		{"one value", []int{9}},
		{"already closed and empty", nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := make(chan int, len(tc.vals))
			for _, v := range tc.vals {
				in <- v
			}
			close(in)

			var got []int
			runWithTimeout(t, 2*time.Second, "ContextWorker", func() {
				ContextWorker(context.Background(), in, func(v int) {
					got = append(got, v)
				})
			})
			if !equalInts(got, tc.vals) {
				t.Errorf("ContextWorker processed %v, want %v", got, tc.vals)
			}
		})
	}
}

func Test10_ContextWorkerReceivesWhileTheChannelIsOpen(t *testing.T) {
	in := make(chan int)
	var got []int
	done := make(chan struct{})

	go func() {
		defer close(done)
		ContextWorker(context.Background(), in, func(v int) {
			got = append(got, v)
		})
	}()

	runWithTimeout(t, 2*time.Second, "sending to ContextWorker", func() {
		in <- 4
		in <- 5
		close(in)
		<-done
	})

	if !equalInts(got, []int{4, 5}) {
		t.Errorf("ContextWorker processed %v, want [4 5]", got)
	}
}

func Test10_ContextWorkerReturnsWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	in := make(chan int)
	returned := make(chan struct{})

	go func() {
		defer close(returned)
		ContextWorker(ctx, in, func(int) {
			t.Error("fn was called, but nothing was sent on in")
		})
	}()

	select {
	case <-returned:
		t.Fatal("ContextWorker returned while in was still open and ctx had not been cancelled: " +
			"it must stay blocked on receive until one of those happens")
	case <-time.After(50 * time.Millisecond):
	}

	cancel()

	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("ContextWorker did not return after ctx was cancelled: select on ctx.Done() as well as in")
	}
}

func Test10_ContextWorkerIgnoresAnAlreadyCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	in := make(chan int)
	runWithTimeout(t, 2*time.Second, "ContextWorker on a cancelled context", func() {
		ContextWorker(ctx, in, func(int) {
			t.Error("fn was called on an already-cancelled context with no value ready")
		})
	})
}

func Test10_ContextWorkerStopsAfterSomeValues(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	in := make(chan int)
	processed := make(chan int, 2)
	done := make(chan struct{})

	go func() {
		defer close(done)
		ContextWorker(ctx, in, func(v int) {
			processed <- v
		})
	}()

	runWithTimeout(t, 2*time.Second, "ContextWorker cancelled after two values", func() {
		in <- 1
		in <- 2
		if v := <-processed; v != 1 {
			t.Errorf("first value = %d, want 1", v)
		}
		if v := <-processed; v != 2 {
			t.Errorf("second value = %d, want 2", v)
		}
		cancel()
		<-done
	})
}
