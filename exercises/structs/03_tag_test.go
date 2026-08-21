package structs

import "testing"

func Test03_Tag(t *testing.T) {
	type rec struct {
		Name string `json:"name" db:"full_name"`
		Age  int    `json:"age"`
	}

	tests := []struct {
		name  string
		v     any
		field string
		key   string
		want  string
	}{
		{"json name", rec{}, "Name", "json", "name"},
		{"db name", rec{}, "Name", "db", "full_name"},
		{"json age", rec{}, "Age", "json", "age"},
		{"pointer", &rec{}, "Name", "json", "name"},
		{"nil pointer", (*rec)(nil), "Name", "json", "name"},
		{"missing key", rec{}, "Name", "xml", ""},
		{"missing field", rec{}, "Nope", "json", ""},
		{"nil any", nil, "Name", "json", ""},
		{"non-struct", "ann", "Name", "json", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Tag panicked: %v", r)
				}
			}()
			got := Tag(tc.v, tc.field, tc.key)
			if got != tc.want {
				t.Errorf("Tag(%T, %q, %q) = %q, want %q", tc.v, tc.field, tc.key, got, tc.want)
			}
		})
	}
}
