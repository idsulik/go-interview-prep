package strings

// --- Task 03: ReverseRunes ---------------------------------------------------
// Level: medium | Type: implement
//
// Reverse the sequence of runes in s. "го" becomes "ог", and a multi-byte
// emoji stays one character - it does not get its bytes reversed.
//
// Requirements:
//   - reverse code points, not bytes and not grapheme clusters
//   - empty string returns ""
//   - a single-rune string is unchanged
//
// Interview note: reversing the bytes of a UTF-8 string is the wrong answer
// that still looks plausible on ASCII. Follow-up: this is not grapheme-aware,
// so a combining mark will detach from its letter.
func ReverseRunes(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
