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
func NthRune(s string, n int) (rune, bool) {
	// TODO: implement NthRune
	return 0, false
}
