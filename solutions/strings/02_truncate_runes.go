package strings

// --- Task 02: TruncateRunes --------------------------------------------------
// Level: medium | Type: implement
//
// Return a prefix of s that contains at most n runes. Never cut through the
// middle of a multi-byte character.
//
// Requirements:
//   - n <= 0 returns ""
//   - n >= the rune count returns s (or a string equal to s)
//   - the result is always valid UTF-8 when s is valid UTF-8
//   - empty s returns ""
//
// Interview note: s[:n] looks like "first n characters" and is the most common
// production bug with UTF-8. The index that range yields is a byte index;
// that is where you slice.
func TruncateRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i]
		}
		count++
	}
	return s
}
