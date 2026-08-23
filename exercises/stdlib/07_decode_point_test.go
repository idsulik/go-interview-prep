package stdlib

import "testing"

func Test07_DecodePoint(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    Point
		wantErr bool
	}{
		{"lowercase keys", `{"x":1,"y":2}`, Point{1, 2}, false},
		{"zeros", `{"x":0,"y":0}`, Point{0, 0}, false},
		{"negative", `{"x":-3,"y":4}`, Point{-3, 4}, false},
		{"invalid", `{`, Point{}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodePoint([]byte(tc.in))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("DecodePoint(%s) = %+v, nil, want an error", tc.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("DecodePoint(%s) unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("DecodePoint(%s) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}
