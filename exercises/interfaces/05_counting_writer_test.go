package interfaces

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func Test05_CountingWriter(t *testing.T) {
	buf := &bytes.Buffer{}
	w, n := CountingWriter(buf)
	if w == nil || n == nil {
		t.Fatal("CountingWriter returned a nil writer or a nil counter")
	}
	if *n != 0 {
		t.Errorf("counter starts at %d, want 0", *n)
	}

	got, err := w.Write([]byte("hi"))
	if err != nil {
		t.Fatalf("Write: unexpected error %v", err)
	}
	if got != 2 {
		t.Errorf("Write returned n=%d, want 2", got)
	}
	if buf.String() != "hi" {
		t.Errorf("underlying writer got %q, want %q", buf.String(), "hi")
	}
	if *n != 2 {
		t.Errorf("counter = %d after Write(%q), want 2", *n, "hi")
	}

	_, _ = w.Write([]byte("!"))
	if *n != 3 {
		t.Errorf("counter = %d after a second Write, want 3: the same *int must accumulate", *n)
	}
}

type stubWriter struct {
	n   int
	err error
}

func (s stubWriter) Write(p []byte) (int, error) {
	return s.n, s.err
}

func Test05_CountingWriterForwardsError(t *testing.T) {
	wantErr := errors.New("boom")
	w, n := CountingWriter(stubWriter{n: 2, err: wantErr})
	if w == nil || n == nil {
		t.Fatal("CountingWriter returned a nil writer or a nil counter")
	}

	got, err := w.Write([]byte("abcd"))
	if got != 2 {
		t.Errorf("Write returned n=%d, want 2 (what the underlying writer accepted)", got)
	}
	if !errors.Is(err, wantErr) {
		t.Errorf("Write error = %v, want the underlying error", err)
	}
	if *n != 2 {
		t.Errorf("counter = %d, want 2: count the bytes that were accepted even on error", *n)
	}
}

func Test05_CountingWriterIsWriter(t *testing.T) {
	w, n := CountingWriter(io.Discard)
	if w == nil || n == nil {
		t.Fatal("CountingWriter returned a nil writer or a nil counter")
	}
	if _, err := io.WriteString(w, "ok"); err != nil {
		t.Fatalf("io.WriteString: %v", err)
	}
	if *n != 2 {
		t.Errorf("counter = %d after io.WriteString, want 2", *n)
	}
}
