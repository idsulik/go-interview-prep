package contextpkg

import (
	"context"
	"runtime"
	"testing"
	"time"
)

func Test04_Either(t *testing.T) {
	t.Run("a cancels", func(t *testing.T) {
		a, stopA := context.WithCancel(context.Background())
		defer stopA()
		b, stopB := context.WithCancel(context.Background())
		defer stopB()

		ctx, cancel := Either(a, b)
		if ctx == nil || cancel == nil {
			t.Fatal("Either returned a nil context or a nil cancel func")
		}
		defer cancel()

		stopA()
		runWithTimeout(t, time.Second, "waiting for Either after a cancel", func() {
			<-ctx.Done()
		})
		if b.Err() != nil {
			t.Error("cancelling a cancelled b as well")
		}
	})

	t.Run("b cancels", func(t *testing.T) {
		a, stopA := context.WithCancel(context.Background())
		defer stopA()
		b, stopB := context.WithCancel(context.Background())
		defer stopB()

		ctx, cancel := Either(a, b)
		if ctx == nil || cancel == nil {
			t.Fatal("Either returned a nil context or a nil cancel func")
		}
		defer cancel()

		stopB()
		runWithTimeout(t, time.Second, "waiting for Either after b cancel", func() {
			<-ctx.Done()
		})
	})

	t.Run("cancel result leaves parents live", func(t *testing.T) {
		a, stopA := context.WithCancel(context.Background())
		defer stopA()
		b, stopB := context.WithCancel(context.Background())
		defer stopB()

		ctx, cancel := Either(a, b)
		if ctx == nil || cancel == nil {
			t.Fatal("Either returned a nil context or a nil cancel func")
		}
		cancel()
		cancel() // second call must not panic

		runWithTimeout(t, time.Second, "waiting for Either after cancel()", func() {
			<-ctx.Done()
		})
		if a.Err() != nil || b.Err() != nil {
			t.Errorf("cancel() cancelled a parent: a.Err=%v b.Err=%v", a.Err(), b.Err())
		}
	})

	t.Run("already done", func(t *testing.T) {
		a, stopA := context.WithCancel(context.Background())
		stopA()
		b, stopB := context.WithCancel(context.Background())
		defer stopB()

		ctx, cancel := Either(a, b)
		if ctx == nil || cancel == nil {
			t.Fatal("Either returned a nil context or a nil cancel func")
		}
		defer cancel()

		runWithTimeout(t, time.Second, "Either on an already-done parent", func() {
			<-ctx.Done()
		})
	})
}

func Test04_EitherDoesNotLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	a, stopA := context.WithCancel(context.Background())
	b, stopB := context.WithCancel(context.Background())
	ctx, cancel := Either(a, b)
	if ctx == nil || cancel == nil {
		stopA()
		stopB()
		t.Fatal("Either returned a nil context or a nil cancel func")
	}
	cancel()
	runWithTimeout(t, time.Second, "Either after cancel", func() {
		<-ctx.Done()
	})
	stopA()
	stopB()

	got, ok := waitForGoroutines(before + 1)
	if !ok {
		t.Errorf("Either left goroutines running after cancel: have %d, started from %d", got, before)
	}
}
