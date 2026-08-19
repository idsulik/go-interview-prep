package strings

import (
	"testing"

	"goprep/internal/buildinfo"
)

func Test05_Concat(t *testing.T) {
	tests := []struct {
		name  string
		parts []string
		want  string
	}{
		{"two words", []string{"hello", "world"}, "helloworld"},
		{"with empty middle", []string{"a", "", "b"}, "ab"},
		{"cyrillic", []string{"при", "вет"}, "привет"},
		{"single", []string{"only"}, "only"},
		{"all empty", []string{"", ""}, ""},
		{"empty slice", []string{}, ""},
		{"nil slice", nil, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Concat(tc.parts)
			if got != tc.want {
				t.Errorf("Concat(%q) = %q, want %q", tc.parts, got, tc.want)
			}
		})
	}
}

func Test05_ConcatLinearTime(t *testing.T) {
	if buildinfo.RaceEnabled {
		t.Skip("allocation counts are not reliable under the race detector")
	}

	parts := make([]string, 32)
	for i := range parts {
		parts[i] = "hello!!"
	}

	allocs := testing.AllocsPerRun(50, func() {
		_ = Concat(parts)
	})
	if allocs > 8 {
		t.Errorf("Concat allocated %.0f time(s) per call, want at most 8: += in a loop allocates once per part", allocs)
	}
}
