package strings

import "unicode/utf8"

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
//
// Interview note: this is strings.Map. The interesting bits are the drop rule
// and not using +=. A follow-up is "what does f receive for invalid UTF-8?"
func MapRunes(s string, f func(rune) rune) string {
	buf := make([]byte, 0, len(s))
	for _, r := range s {
		nr := f(r)
		if nr < 0 {
			continue
		}
		buf = utf8.AppendRune(buf, nr)
	}
	return string(buf)
}
