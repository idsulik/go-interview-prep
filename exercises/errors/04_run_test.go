package errors

import (
	stderrors "errors"
	"testing"
)

func Test04_Run(t *testing.T) {
	root := newSentinel("gone")

	t.Run("nil", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Run panicked: %v", r)
			}
		}()
		if got := Run(func() error { return nil }); got != nil {
			t.Errorf("Run(nil) = %v, want nil", got)
		}
	})

	t.Run("returned error", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Run panicked: %v", r)
			}
		}()
		got := Run(func() error { return root })
		if got != root {
			t.Errorf("Run(returned error) = %v, want the same error", got)
		}
	})

	t.Run("panic error", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Run panicked: %v; it must return the panic value when that value is an error", r)
			}
		}()
		got := Run(func() error { panic(root) })
		if !stderrors.Is(got, root) {
			t.Errorf("Run(panic(error)) = %v, want that error", got)
		}
	})

	t.Run("panic string", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Run panicked: %v; it must turn a non-error panic into an error", r)
			}
		}()
		got := Run(func() error { panic("boom") })
		if got == nil {
			t.Fatal("Run(panic(\"boom\")) = nil, want an error")
		}
		if got.Error() != "boom" {
			t.Errorf("Run(panic(\"boom\")).Error() = %q, want %q", got.Error(), "boom")
		}
	})
}
