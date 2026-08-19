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
func Prefix(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if n >= len(s) {
		return s
	}
	return s[:n]
}
