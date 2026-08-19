package strings

// --- Task 07: FindRune -------------------------------------------------------
// Level: medium | Type: fix
//
// FindRune should return the byte index of the first rune r in s, or -1 if r
// does not occur. The loop below compiles and works for ASCII, but misses every
// multi-byte character.
//
// Find the bug and fix it. Keep the signature.
func FindRune(s string, r rune) int {
	for i := 0; i < len(s); i++ {
		if rune(s[i]) == r {
			return i
		}
	}
	return -1
}
