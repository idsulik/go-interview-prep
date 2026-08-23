package stdlib

import (
	"bytes"
	"encoding/json"
	"testing"
)

func Test02_MarshalUser(t *testing.T) {
	tests := []struct {
		name string
		in   User
		want string
	}{
		{"admin false omits empty bio", User{Name: "a", Admin: false}, `{"name":"a","admin":false}`},
		{"admin true", User{Name: "bob", Admin: true, Bio: "hi"}, `{"name":"bob","admin":true,"bio":"hi"}`},
		{"empty name", User{}, `{"name":"","admin":false}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MarshalUser(tc.in)
			if err != nil {
				t.Fatalf("MarshalUser(%+v) unexpected error: %v", tc.in, err)
			}
			if !json.Valid(got) {
				t.Fatalf("MarshalUser(%+v) = %q, not valid JSON", tc.in, got)
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, []byte(tc.want)); err != nil {
				t.Fatal(err)
			}
			var gotBuf bytes.Buffer
			if err := json.Compact(&gotBuf, got); err != nil {
				t.Fatalf("MarshalUser(%+v) = %q, compact: %v", tc.in, got, err)
			}
			if gotBuf.String() != compact.String() {
				t.Errorf("MarshalUser(%+v) = %s, want %s", tc.in, gotBuf.Bytes(), compact.Bytes())
			}
		})
	}
}
