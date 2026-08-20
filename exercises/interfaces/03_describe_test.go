package interfaces

import "testing"

func Test03_Describe(t *testing.T) {
	tests := []struct {
		name string
		v    any
		want string
	}{
		{"nil interface", nil, "nil"},
		{"int", 7, "int 7"},
		{"zero int", 0, "int 0"},
		{"string", "hi", `string "hi"`},
		{"empty string", "", `string ""`},
		{"bytes", []byte("abc"), "bytes 3"},
		{"nil bytes", []byte(nil), "bytes 0"},
		{"typed nil pointer", (*int)(nil), "unknown *int"},
		{"float", 1.5, "unknown float64"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Describe(tc.v)
			if got != tc.want {
				t.Errorf("Describe(%#v) = %q, want %q", tc.v, got, tc.want)
			}
		})
	}
}
