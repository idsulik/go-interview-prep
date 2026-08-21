package errors

import (
	stderrors "errors"
	"testing"
)

func Test03_Annotate(t *testing.T) {
	root := newSentinel("gone")

	t.Run("nil stays nil", func(t *testing.T) {
		if got := Annotate(nil, "save"); got != nil {
			t.Errorf("Annotate(nil, ...) = %v, want nil", got)
		}
	})

	t.Run("message", func(t *testing.T) {
		got := Annotate(root, "save")
		if got == nil {
			t.Fatal("Annotate returned nil, want an error")
		}
		if want := "save: gone"; got.Error() != want {
			t.Errorf("Annotate(...).Error() = %q, want %q", got.Error(), want)
		}
	})

	t.Run("original still matches", func(t *testing.T) {
		got := Annotate(wrap("inner", root), "save")
		if got == nil {
			t.Fatal("Annotate returned nil, want an error")
		}
		if !stderrors.Is(got, root) {
			t.Errorf("the original error is no longer detectable after Annotate")
		}
	})
}
