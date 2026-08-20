package concurrency

import (
	"context"
	"errors"
	"testing"
	"time"
)

func Test11_FetchWithTimeout(t *testing.T) {
	t.Run("returns the fetched value", func(t *testing.T) {
		var got string
		var err error
		runWithTimeout(t, 2*time.Second, "FetchWithTimeout", func() {
			got, err = FetchWithTimeout(context.Background(), time.Second, func(context.Context) (string, error) {
				return "ok", nil
			})
		})
		if err != nil || got != "ok" {
			t.Errorf("FetchWithTimeout = (%q, %v), want (\"ok\", nil)", got, err)
		}
	})

	t.Run("returns the fetch error", func(t *testing.T) {
		want := errors.New("boom")
		var got string
		var err error
		runWithTimeout(t, 2*time.Second, "FetchWithTimeout", func() {
			got, err = FetchWithTimeout(context.Background(), time.Second, func(context.Context) (string, error) {
				return "", want
			})
		})
		if got != "" || !errors.Is(err, want) {
			t.Errorf("FetchWithTimeout = (%q, %v), want (\"\", boom)", got, err)
		}
	})
}

func Test11_FetchWithTimeoutCancelsOnError(t *testing.T) {
	var child context.Context
	runWithTimeout(t, 2*time.Second, "FetchWithTimeout", func() {
		_, _ = FetchWithTimeout(context.Background(), time.Hour, func(ctx context.Context) (string, error) {
			child = ctx
			return "", errors.New("boom")
		})
	})

	if child == nil {
		t.Fatal("fetch was never called")
	}
	if !ctxIsDone(child) {
		t.Error("the derived context is still running after FetchWithTimeout returned an error")
	}
}

func Test11_FetchWithTimeoutCancelsOnSuccess(t *testing.T) {
	var child context.Context
	runWithTimeout(t, 2*time.Second, "FetchWithTimeout", func() {
		_, _ = FetchWithTimeout(context.Background(), time.Hour, func(ctx context.Context) (string, error) {
			child = ctx
			return "ok", nil
		})
	})

	if child == nil {
		t.Fatal("fetch was never called")
	}
	if !ctxIsDone(child) {
		t.Error("the derived context is still running after FetchWithTimeout returned successfully")
	}
}

func Test11_FetchWithTimeoutPassesALiveContext(t *testing.T) {
	parent := context.Background()
	runWithTimeout(t, 2*time.Second, "FetchWithTimeout", func() {
		_, _ = FetchWithTimeout(parent, time.Hour, func(ctx context.Context) (string, error) {
			if ctx == parent {
				t.Error("fetch received the parent context: derive a child with context.WithTimeout")
			}
			if ctxIsDone(ctx) {
				t.Error("the derived context was already cancelled when fetch started: cancel after fetch returns, not before")
			}
			return "ok", nil
		})
	})
}

func ctxIsDone(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	default:
		return false
	}
}
