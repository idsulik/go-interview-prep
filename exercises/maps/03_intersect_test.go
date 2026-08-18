package maps

import "testing"

func Test03_Intersect(t *testing.T) {
	tests := []struct {
		name string
		a, b []string
		want []string
	}{
		{"partial overlap", []string{"a", "b", "c"}, []string{"b", "c", "d"}, []string{"b", "c"}},
		{"no overlap", []string{"a"}, []string{"b"}, []string{}},
		{"identical", []string{"a", "b"}, []string{"a", "b"}, []string{"a", "b"}},
		{"a is smaller", []string{"b"}, []string{"a", "b", "c"}, []string{"b"}},
		{"b is smaller", []string{"a", "b", "c"}, []string{"c"}, []string{"c"}},
		{"a empty", nil, []string{"a"}, []string{}},
		{"b empty", []string{"a"}, nil, []string{}},
		{"both empty", nil, nil, []string{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := newSet(tc.a...), newSet(tc.b...)
			aLen, bLen := len(a), len(b)

			got := Intersect(a, b)
			if got == nil {
				t.Fatal("Intersect returned nil, want an empty non-nil map")
			}
			if !equalStrings(setKeys(got), tc.want) {
				t.Errorf("Intersect(%v, %v) = %v, want %v", tc.a, tc.b, setKeys(got), tc.want)
			}
			if len(a) != aLen || len(b) != bLen {
				t.Errorf("Intersect modified its inputs: len(a) = %d (want %d), len(b) = %d (want %d)", len(a), aLen, len(b), bLen)
			}
		})
	}
}

func Test03_IntersectResultIsIndependent(t *testing.T) {
	a, b := newSet("x", "y"), newSet("x")

	got := Intersect(a, b)
	if got == nil {
		t.Fatal("Intersect returned nil, want an empty non-nil map")
	}
	got["added"] = struct{}{}

	if _, ok := a["added"]; ok {
		t.Error("Intersect returned one of its arguments instead of a new map")
	}
	if _, ok := b["added"]; ok {
		t.Error("Intersect returned one of its arguments instead of a new map")
	}
}
