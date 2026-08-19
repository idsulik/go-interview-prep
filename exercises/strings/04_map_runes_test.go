package strings

import (
	"testing"
	"unicode/utf8"

	"goprep/internal/buildinfo"
)

func Test04_MapRunes(t *testing.T) {
	identity := func(r rune) rune { return r }
	dropB := func(r rune) rune {
		if r == 'b' || r == 'б' {
			return -1
		}
		return r
	}
	upperASCII := func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r - ('a' - 'A')
		}
		return r
	}

	tests := []struct {
		name string
		s    string
		f    func(rune) rune
		want string
	}{
		{"identity ascii", "hello", identity, "hello"},
		{"identity cyrillic", "го", identity, "го"},
		{"upper ascii", "AbC", upperASCII, "ABC"},
		{"drop one ascii", "abc", dropB, "ac"},
		{"drop cyrillic", "абв", dropB, "ав"},
		{"drop all", "xy", func(rune) rune { return -1 }, ""},
		{"empty", "", identity, ""},
		{"emoji kept", "a🙂b", dropB, "a🙂"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MapRunes(tc.s, tc.f)
			if got != tc.want {
				t.Errorf("MapRunes(%q) = %q, want %q", tc.s, got, tc.want)
			}
		})
	}
}

func Test04_MapRunesWalksRunes(t *testing.T) {
	var seen []rune
	got := MapRunes("го", func(r rune) rune {
		seen = append(seen, r)
		return r
	})
	if got != "го" {
		t.Errorf("MapRunes(%q, identity) = %q, want %q", "го", got, "го")
	}
	if !equalRunes(seen, []rune{'г', 'о'}) {
		t.Errorf("f was called with %q, want [г о]: iterate with range, not by indexing bytes", string(seen))
	}
}

func Test04_MapRunesInvalidUTF8(t *testing.T) {
	in := string([]byte{0xff, 'a'})
	var seen []rune
	got := MapRunes(in, func(r rune) rune {
		seen = append(seen, r)
		return r
	})
	if !equalRunes(seen, []rune{utf8.RuneError, 'a'}) {
		t.Errorf("f was called with %v, want [%d, %d] (utf8.RuneError then 'a')", seen, utf8.RuneError, 'a')
	}
	if got != string(utf8.RuneError)+"a" {
		t.Errorf("MapRunes on invalid UTF-8 = %q, want the replacement rune followed by 'a'", got)
	}
}

func Test04_MapRunesLinearTime(t *testing.T) {
	if buildinfo.RaceEnabled {
		t.Skip("allocation counts are not reliable under the race detector")
	}

	s := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789xy"
	allocs := testing.AllocsPerRun(50, func() {
		_ = MapRunes(s, func(r rune) rune { return r + 1 })
	})
	if allocs > 16 {
		t.Errorf("MapRunes allocated %.0f time(s) per call, want at most 16: use strings.Builder (or equivalent), not += in a loop", allocs)
	}
}
