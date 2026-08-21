package contextpkg

import (
	"context"
	"errors"
	"testing"
	"time"
)

func Test06_Await(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Await(ctx) }()

	select {
	case err := <-done:
		t.Fatalf("Await returned %v before cancel; it must wait until ctx is done", err)
	case <-time.After(30 * time.Millisecond):
	}

	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Await after cancel = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Await did not return after cancel")
	}
}

func Test06_AwaitAlreadyDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var err error
	runWithTimeout(t, time.Second, "Await", func() {
		err = Await(ctx)
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Await(already done) = %v, want context.Canceled", err)
	}
}
