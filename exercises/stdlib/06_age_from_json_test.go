package stdlib

import "testing"

func Test06_AgeFromJSON(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    int
		wantErr bool
	}{
		{"seven", `{"age":7}`, 7, false},
		{"zero", `{"age":0}`, 0, false},
		{"with extra", `{"age":3,"name":"x"}`, 3, false},
		{"missing", `{"name":"x"}`, 0, true},
		{"not object", `[]`, 0, true},
		{"invalid", `{`, 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AgeFromJSON([]byte(tc.in))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("AgeFromJSON(%s) = %d, nil, want an error", tc.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("AgeFromJSON(%s) unexpected error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("AgeFromJSON(%s) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}
