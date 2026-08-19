package strings

import "unicode/utf8"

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
