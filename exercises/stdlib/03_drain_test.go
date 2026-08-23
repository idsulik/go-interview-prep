package stdlib

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type errReader struct {
	data string
	err  error
	n    int
}

func (e *errReader) Read(p []byte) (int, error) {
	if e.n >= len(e.data) {
		return 0, e.err
	}
	n := copy(p, e.data[e.n:])
	e.n += n
	if e.n >= len(e.data) {
		return n, e.err
	}
	return n, nil
}

func Test03_Drain(t *testing.T) {
	boom := errors.New("boom")

	tests := []struct {
		name    string
		r       io.Reader
		want    []byte
		wantErr error
	}{
		{"content", strings.NewReader("hello"), []byte("hello"), nil},
		{"empty", strings.NewReader(""), []byte{}, nil},
		{"error after bytes", &errReader{data: "ab", err: boom}, []byte("ab"), boom},
		{"error immediately", &errReader{data: "", err: boom}, []byte{}, boom},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Drain(tc.r)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Drain error = %v, want %v", err, tc.wantErr)
			}
			if got == nil {
				t.Fatal("Drain returned nil slice, want non-nil (empty is fine)")
			}
			if !equalBytes(got, tc.want) {
				t.Errorf("Drain = %q, want %q", got, tc.want)
			}
		})
	}
}
