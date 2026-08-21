package errors

import "testing"

func Test06_TimedOut(t *testing.T) {
	t.Run("sentinel", func(t *testing.T) {
		if !TimedOut(ErrTimeout) {
			t.Error("TimedOut(ErrTimeout) = false, want true")
		}
	})

	t.Run("nil", func(t *testing.T) {
		if TimedOut(nil) {
			t.Error("TimedOut(nil) = true, want false")
		}
	})

	t.Run("other error", func(t *testing.T) {
		if TimedOut(newSentinel("other")) {
			t.Error("TimedOut(other) = true, want false")
		}
	})

	t.Run("wrapped", func(t *testing.T) {
		err := wrap("read", ErrTimeout)
		if !TimedOut(err) {
			t.Errorf("TimedOut(wrapped timeout) = false, want true")
		}
	})
}
