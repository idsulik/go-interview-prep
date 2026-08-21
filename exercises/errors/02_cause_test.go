package errors

import "testing"

func Test02_Cause(t *testing.T) {
	root := newSentinel("root")
	one := wrap("one", root)
	two := wrap("two", one)

	tests := []struct {
		name string
		err  error
		want error
	}{
		{"nil", nil, nil},
		{"plain", root, root},
		{"one wrap", one, root},
		{"two wraps", two, root},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Cause(tc.err)
			if got != tc.want {
				t.Errorf("Cause(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
