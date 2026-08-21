package errors

import (
	stderrors "errors"
	"testing"
)

func Test07_Wrap(t *testing.T) {
	root := newSentinel("gone")

	t.Run("nil", func(t *testing.T) {
		if got := Wrap(nil, "save"); got != nil {
			t.Errorf("Wrap(nil, ...) = %v, want nil", got)
		}
	})

	t.Run("message", func(t *testing.T) {
		got := Wrap(root, "save")
		if got == nil {
			t.Fatal("Wrap returned nil, want an error")
		}
		if want := "save: gone"; got.Error() != want {
			t.Errorf("Wrap(...).Error() = %q, want %q", got.Error(), want)
		}
	})

	t.Run("original still matches", func(t *testing.T) {
		got := Wrap(root, "save")
		if got == nil {
			t.Fatal("Wrap returned nil, want an error")
		}
		if !stderrors.Is(got, root) {
			t.Error("the original error is no longer detectable after Wrap")
		}
	})
}
