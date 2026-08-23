package stdlib

import "testing"

func Test01_SortPeople(t *testing.T) {
	tests := []struct {
		name string
		in   []Person
		want []Person
	}{
		{
			"by age",
			[]Person{{"b", 30}, {"a", 20}},
			[]Person{{"a", 20}, {"b", 30}},
		},
		{
			"same age by name",
			[]Person{{"b", 20}, {"a", 20}, {"c", 20}},
			[]Person{{"a", 20}, {"b", 20}, {"c", 20}},
		},
		{
			"mixed",
			[]Person{{"z", 40}, {"a", 20}, {"m", 20}, {"b", 30}},
			[]Person{{"a", 20}, {"m", 20}, {"b", 30}, {"z", 40}},
		},
		{"single", []Person{{"a", 1}}, []Person{{"a", 1}}},
		{"empty", []Person{}, []Person{}},
		{"nil", nil, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var in []Person
			if tc.in != nil {
				in = append([]Person(nil), tc.in...)
			}
			SortPeople(in)
			if !equalPeople(in, tc.want) {
				t.Errorf("SortPeople(%v) = %v, want %v", tc.in, in, tc.want)
			}
		})
	}
}
