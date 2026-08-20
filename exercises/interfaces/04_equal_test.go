package interfaces

import "testing"

func Test04_Equal(t *testing.T) {
	seven := 7
	also := 7
	other := 8

	tests := []struct {
		name string
		a, b any
		want bool
	}{
		{"both nil", nil, nil, true},
		{"same int", 1, 1, true},
		{"different int", 1, 2, false},
		{"int vs int64", 1, int64(1), false},
		{"same string", "x", "x", true},
		{"typed nils same type", (*int)(nil), (*int)(nil), true},
		{"typed nil vs nil interface", (*int)(nil), nil, false},
		{"nil interface vs typed nil", nil, (*int)(nil), false},
		{"same pointer", &seven, &seven, true},
		{"equal ints different pointers", &seven, &also, false},
		{"different pointers", &seven, &other, false},
		{"nil vs value", nil, 0, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Equal(%#v, %#v) panicked: %v", tc.a, tc.b, r)
				}
			}()
			got := Equal(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("Equal(%#v, %#v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func Test04_EqualIncomparableDoesNotPanic(t *testing.T) {
	tests := []struct {
		name string
		a, b any
	}{
		{"slices", []int{1}, []int{1}},
		{"maps", map[string]int{"a": 1}, map[string]int{"a": 1}},
		{"funcs", func() {}, func() {}},
		{"nil funcs", (func())(nil), (func())(nil)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Equal on incomparable values panicked: %v; return false instead", r)
				}
			}()
			if Equal(tc.a, tc.b) {
				t.Errorf("Equal(%T, %T) = true, want false: incomparable dynamic types are not equal", tc.a, tc.b)
			}
		})
	}
}
