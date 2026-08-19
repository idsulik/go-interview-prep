package strings

// --- Task 06: Prefix ---------------------------------------------------------
// Level: easy | Type: fix
//
// Prefix should return the first n runes of s. The implementation below looks
// reasonable and even works for ASCII, but the test fails on anything that is
// not a single byte per character.
//
// Find the bug and fix it. Keep the signature.
// n <= 0 returns "". If n is past the last rune, return s.
//
// Interview note: this is s[:n] in the wild. It survives review because every
// test string was ASCII. The length of a string is bytes; the "length" people
// mean is almost always runes.
func Prefix(s string, n int) string {
	// The bug was treating n as a byte count: len(s) and s[:n] are both in
	// bytes, so ASCII happened to work.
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
