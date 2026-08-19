package strings

// --- Task 04: MapRunes -------------------------------------------------------
// Level: hard | Type: implement
//
// Apply f to every rune of s and return the concatenation of the results.
// If f returns a negative rune, drop that character with no replacement.
//
// Requirements:
//   - iterate runes, not bytes: f sees 'г', never a continuation byte
//   - an invalid UTF-8 byte is passed to f as utf8.RuneError
//   - empty s returns ""
//   - dropping every rune returns ""
//   - do not concatenate with += in a loop; build the result in linear time
func MapRunes(s string, f func(rune) rune) string {
	// TODO: implement MapRunes
	return ""
}
