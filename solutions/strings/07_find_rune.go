package strings

// --- Task 07: FindRune -------------------------------------------------------
// Level: medium | Type: fix
//
// FindRune should return the byte index of the first rune r in s, or -1 if r
// does not occur. The loop below compiles and works for ASCII, but misses every
// multi-byte character.
//
// Find the bug and fix it. Keep the signature.
//
// Interview note: rune(s[i]) widens a byte; it does not decode a character.
// range already yields the byte index of each rune, which is the value this
// function is supposed to return. strings.IndexRune is the stdlib version.
func FindRune(s string, r rune) int {
	// The bug was `rune(s[i])`: that is the i-th byte, zero-extended, not the
	// i-th character. Multi-byte runes never compared equal, and a continuation
	// byte could false-match a small rune value.
	for i, rr := range s {
		if rr == r {
			return i
		}
	}
	return -1
}
