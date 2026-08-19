package strings

// --- Task 01: NthRune --------------------------------------------------------
// Level: easy | Type: implement
//
// Return the n-th rune of s (0-based) and whether it exists.
//
// Requirements:
//   - n counts runes, not bytes: NthRune("го", 1) is 'о', not a continuation byte
//   - if n < 0 or n is past the last rune, return 0, false
//   - an empty string yields 0, false
//   - iterate the way range does: an invalid UTF-8 byte is one rune, utf8.RuneError
//
// Interview note: "what does s[i] give you?" is the question. Indexing is in
// bytes; the i-th character needs a decode loop. []rune(s)[n] works and
// allocates; range does not.
func NthRune(s string, n int) (rune, bool) {
	if n < 0 {
		return 0, false
	}
	i := 0
	for _, r := range s {
		if i == n {
			return r, true
		}
		i++
	}
	return 0, false
}
