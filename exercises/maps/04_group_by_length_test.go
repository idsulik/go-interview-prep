package maps

import "testing"

func Test04_GroupByLength(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want map[int][]string
	}{
		{
			"basic",
			[]string{"a", "bb", "cc", "ddd"},
			map[int][]string{1: {"a"}, 2: {"bb", "cc"}, 3: {"ddd"}},
		},
		{
			"input order preserved within a group",
			[]string{"zz", "aa", "mm"},
			map[int][]string{2: {"zz", "aa", "mm"}},
		},
		{
			"runes not bytes",
			[]string{"über", "abcd", "日本語"},
			map[int][]string{4: {"über", "abcd"}, 3: {"日本語"}},
		},
		{
			"empty string is group zero",
			[]string{"", "a"},
			map[int][]string{0: {""}, 1: {"a"}},
		},
		{"empty input", nil, map[int][]string{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := GroupByLength(tc.in)
			if got == nil {
				t.Fatal("GroupByLength returned nil, want an empty non-nil map")
			}
			if len(got) != len(tc.want) {
				t.Fatalf("GroupByLength(%q) = %v, want %v", tc.in, got, tc.want)
			}
			for k, want := range tc.want {
				if !equalStrings(got[k], want) {
					t.Errorf("GroupByLength(%q)[%d] = %v, want %v", tc.in, k, got[k], want)
				}
			}
		})
	}
}
