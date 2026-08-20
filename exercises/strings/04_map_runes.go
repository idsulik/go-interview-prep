package strings

// --- Task 04: MapRunes -------------------------------------------------------
// Level: hard | Type: implement
//
// Apply f to every rune of s and return the concatenation of the results.
// If f returns a negative rune, drop that character with no replacement.
//
// Requirements:
//   - f is applied to each rune of s
//   - an invalid UTF-8 byte is passed to f as utf8.RuneError
//   - empty s returns ""
//   - dropping every rune returns ""
//   - build the result in linear time; += in a loop is not acceptable
func MapRunes(s string, f func(rune) rune) string {
	// TODO: implement MapRunes
	return ""
}
