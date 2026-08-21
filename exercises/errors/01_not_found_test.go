package errors

import (
	stderrors "errors"
	"testing"
)

func Test01_NotFound(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain name", "alice", "alice not found"},
		{"empty name", "", " not found"},
		{"spaces kept", "a b", "a b not found"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NotFound(tc.in)
			if got == nil {
				t.Fatal("NotFound returned nil, want an error")
			}
			if got.Error() != tc.want {
				t.Errorf("NotFound(%q).Error() = %q, want %q", tc.in, got.Error(), tc.want)
			}
			var nf *NotFoundError
			if !stderrors.As(got, &nf) {
				t.Fatalf("NotFound(%q) is %T, want *NotFoundError", tc.in, got)
			}
			if nf.Name != tc.in {
				t.Errorf("NotFoundError.Name = %q, want %q", nf.Name, tc.in)
			}
		})
	}
}
