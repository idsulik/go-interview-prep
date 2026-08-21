package structs

import "testing"

func Test01_Overlay(t *testing.T) {
	tests := []struct {
		name string
		base User
		over User
		want User
	}{
		{"both zero", User{}, User{}, User{}},
		{"over empty keeps base", User{Name: "ann", Email: "a@x", Age: 3}, User{}, User{Name: "ann", Email: "a@x", Age: 3}},
		{"over name only", User{Name: "ann", Email: "a@x", Age: 3}, User{Name: "bob"}, User{Name: "bob", Email: "a@x", Age: 3}},
		{"over all", User{Name: "ann", Email: "a@x", Age: 3}, User{Name: "bob", Email: "b@x", Age: 9}, User{Name: "bob", Email: "b@x", Age: 9}},
		{"age zero is not a change", User{Name: "ann", Age: 3}, User{Age: 0}, User{Name: "ann", Age: 3}},
		{"age set", User{Name: "ann", Age: 3}, User{Age: 1}, User{Name: "ann", Age: 1}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			base, over := tc.base, tc.over
			got := Overlay(base, over)
			if got != tc.want {
				t.Errorf("Overlay(%+v, %+v) = %+v, want %+v", tc.base, tc.over, got, tc.want)
			}
			if base != tc.base {
				t.Errorf("base changed: %+v, want %+v", base, tc.base)
			}
			if over != tc.over {
				t.Errorf("over changed: %+v, want %+v", over, tc.over)
			}
		})
	}
}
