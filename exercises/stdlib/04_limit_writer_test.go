package stdlib

import (
	"bytes"
	"testing"
)

func Test04_LimitWriter(t *testing.T) {
	t.Run("fits", func(t *testing.T) {
		var buf bytes.Buffer
		w := LimitWriter(&buf, 5)
		if w == nil {
			t.Fatal("LimitWriter returned nil")
		}
		n, err := w.Write([]byte("hi"))
		if err != nil || n != 2 {
			t.Fatalf("Write = %d, %v, want 2, nil", n, err)
		}
		if buf.String() != "hi" {
			t.Errorf("buf = %q, want %q", buf.String(), "hi")
		}
	})

	t.Run("partial then reject", func(t *testing.T) {
		var buf bytes.Buffer
		w := LimitWriter(&buf, 3)
		if w == nil {
			t.Fatal("LimitWriter returned nil")
		}
		n, err := w.Write([]byte("abcd"))
		if n != 3 {
			t.Errorf("Write n = %d, want 3", n)
		}
		if err == nil {
			t.Fatal("Write that exceeds the limit must return an error")
		}
		if buf.String() != "abc" {
			t.Errorf("buf = %q, want %q", buf.String(), "abc")
		}
		n, err = w.Write([]byte("x"))
		if n != 0 || err == nil {
			t.Errorf("second Write = %d, %v, want 0 and an error", n, err)
		}
		if buf.String() != "abc" {
			t.Errorf("buf changed after reject: %q", buf.String())
		}
	})

	t.Run("n zero", func(t *testing.T) {
		var buf bytes.Buffer
		w := LimitWriter(&buf, 0)
		if w == nil {
			t.Fatal("LimitWriter returned nil")
		}
		n, err := w.Write([]byte("x"))
		if n != 0 || err == nil {
			t.Errorf("Write = %d, %v, want 0 and an error", n, err)
		}
		if buf.Len() != 0 {
			t.Errorf("buf = %q, want empty", buf.String())
		}
	})

	t.Run("n negative", func(t *testing.T) {
		var buf bytes.Buffer
		w := LimitWriter(&buf, -1)
		if w == nil {
			t.Fatal("LimitWriter returned nil")
		}
		n, err := w.Write([]byte("x"))
		if n != 0 || err == nil {
			t.Errorf("Write = %d, %v, want 0 and an error", n, err)
		}
		if buf.Len() != 0 {
			t.Errorf("buf = %q, want empty", buf.String())
		}
	})

	t.Run("two writes fill the limit", func(t *testing.T) {
		var buf bytes.Buffer
		w := LimitWriter(&buf, 4)
		if w == nil {
			t.Fatal("LimitWriter returned nil")
		}
		if _, err := w.Write([]byte("ab")); err != nil {
			t.Fatal(err)
		}
		n, err := w.Write([]byte("cdef"))
		if n != 2 || err == nil {
			t.Errorf("second Write = %d, %v, want 2 and an error", n, err)
		}
		if buf.String() != "abcd" {
			t.Errorf("buf = %q, want %q", buf.String(), "abcd")
		}
	})
}
