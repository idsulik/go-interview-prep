package errors

import (
	stderrors "errors"
	"testing"
)

func Test05_Join(t *testing.T) {
	a := newSentinel("a")
	b := newSentinel("b")

	t.Run("no args", func(t *testing.T) {
		if got := Join(); got != nil {
			t.Errorf("Join() = %v, want nil", got)
		}
	})

	t.Run("all nil", func(t *testing.T) {
		if got := Join(nil, nil); got != nil {
			t.Errorf("Join(nil, nil) = %v, want nil", got)
		}
	})

	t.Run("single", func(t *testing.T) {
		got := Join(a)
		if !stderrors.Is(got, a) {
			t.Errorf("Join(a) does not match a")
		}
	})

	t.Run("nil then one", func(t *testing.T) {
		got := Join(nil, a)
		if !stderrors.Is(got, a) {
			t.Errorf("Join(nil, a) does not match a")
		}
	})

	t.Run("both detectable", func(t *testing.T) {
		got := Join(a, b)
		if got == nil {
			t.Fatal("Join(a, b) = nil, want an error")
		}
		if !stderrors.Is(got, a) {
			t.Error("Join(a, b) does not match a")
		}
		if !stderrors.Is(got, b) {
			t.Error("Join(a, b) does not match b")
		}
	})
}
