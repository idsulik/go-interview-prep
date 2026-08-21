package contextpkg

import (
	"context"
	"testing"
	"time"
)

func Test02_Remaining(t *testing.T) {
	t.Run("no deadline", func(t *testing.T) {
		got, ok := Remaining(context.Background())
		if ok {
			t.Errorf("Remaining(Background) = %v, true, want _, false", got)
		}
		if got != 0 {
			t.Errorf("Remaining(Background) duration = %v, want 0", got)
		}
	})

	t.Run("already expired", func(t *testing.T) {
		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancel()
		got, ok := Remaining(ctx)
		if !ok {
			t.Fatal("Remaining(expired) ok = false, want true")
		}
		if got > 0 {
			t.Errorf("Remaining(expired) = %v, want a duration <= 0", got)
		}
	})

	t.Run("in the future", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
		defer cancel()
		got, ok := Remaining(ctx)
		if !ok {
			t.Fatal("Remaining(hour timeout) ok = false, want true")
		}
		if got < 50*time.Minute {
			t.Errorf("Remaining(hour timeout) = %v, want at least 50m", got)
		}
		if got > time.Hour {
			t.Errorf("Remaining(hour timeout) = %v, want at most 1h", got)
		}
	})
}
