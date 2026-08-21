package structs

import "testing"

func Test07_MarshalUser(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "ann", `{"name":"ann"}`},
		{"empty", "", `{"name":""}`},
		{"spaces", "a b", `{"name":"a b"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MarshalUser(tc.in)
			if got != tc.want {
				t.Errorf("MarshalUser(%q) = %s, want %s", tc.in, got, tc.want)
			}
		})
	}
}
