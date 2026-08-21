package contextpkg

import (
	"context"
	"errors"
	"testing"
)

func Test05_Run(t *testing.T) {
	t.Run("already done", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		called := false
		err := Run(ctx, func() error {
			called = true
			return errors.New("should not run")
		})
		if called {
			t.Error("Run called f on a done context")
		}
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Run(done) = %v, want context.Canceled", err)
		}
	})

	t.Run("runs f", func(t *testing.T) {
		want := errors.New("boom")
		called := false
		err := Run(context.Background(), func() error {
			called = true
			return want
		})
		if !called {
			t.Fatal("Run did not call f on a live context")
		}
		if !errors.Is(err, want) {
			t.Errorf("Run = %v, want the error f returned", err)
		}
	})

	t.Run("f returns nil", func(t *testing.T) {
		err := Run(context.Background(), func() error { return nil })
		if err != nil {
			t.Errorf("Run(live, nil error) = %v, want nil", err)
		}
	})
}
