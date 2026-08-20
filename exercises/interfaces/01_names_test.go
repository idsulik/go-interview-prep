package interfaces

import "testing"

func Test01_Names(t *testing.T) {
	tests := []struct {
		name  string
		items []Named
		want  []string
	}{
		{"several", []Named{stubNamed("a"), stubNamed("b")}, []string{"a", "b"}},
		{"nil element", []Named{stubNamed("a"), nil, stubNamed("c")}, []string{"a", "c"}},
		{"only nil elements", []Named{nil, nil}, []string{}},
		{"empty", []Named{}, []string{}},
		{"nil slice", nil, []string{}},
		{"single", []Named{stubNamed("only")}, []string{"only"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Names panicked: %v; a nil interface has no method table", r)
				}
			}()

			got := Names(tc.items)
			if got == nil {
				t.Fatal("Names returned nil, want an empty non-nil slice")
			}
			if !equalStrings(got, tc.want) {
				t.Errorf("Names(...) = %q, want %q", got, tc.want)
			}
		})
	}
}
