package contextpkg

import (
	"context"
	"errors"
	"testing"
	"time"
)

func Test01_UntilDone(t *testing.T) {
	t.Run("already cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		var err error
		runWithTimeout(t, time.Second, "UntilDone", func() {
			err = UntilDone(ctx)
		})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("UntilDone(cancelled) = %v, want context.Canceled", err)
		}
	})

	t.Run("waits for cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- UntilDone(ctx) }()

		select {
		case err := <-done:
			t.Fatalf("UntilDone returned %v before cancel", err)
		case <-time.After(30 * time.Millisecond):
		}

		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("UntilDone after cancel = %v, want context.Canceled", err)
			}
		case <-time.After(time.Second):
			t.Fatal("UntilDone did not return after cancel")
		}
	})

	t.Run("deadline", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		var err error
		runWithTimeout(t, time.Second, "UntilDone", func() {
			err = UntilDone(ctx)
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("UntilDone(timeout) = %v, want context.DeadlineExceeded", err)
		}
	})
}
