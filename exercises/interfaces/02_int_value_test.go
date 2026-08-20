package interfaces

import "testing"

func Test02_IntValue(t *testing.T) {
	seven := 7
	zero := 0

	tests := []struct {
		name string
		v    any
		n    int
		ok   bool
	}{
		{"plain int", 42, 42, true},
		{"zero int", 0, 0, true},
		{"pointer to int", &seven, 7, true},
		{"pointer to zero", &zero, 0, true},
		{"nil pointer", (*int)(nil), 0, false},
		{"nil interface", nil, 0, false},
		{"int64 is not int", int64(3), 0, false},
		{"string", "7", 0, false},
		{"pointer to string", new(string), 0, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n, ok := IntValue(tc.v)
			if n != tc.n || ok != tc.ok {
				t.Errorf("IntValue(%v) = %d, %v, want %d, %v", tc.v, n, ok, tc.n, tc.ok)
			}
		})
	}
}
