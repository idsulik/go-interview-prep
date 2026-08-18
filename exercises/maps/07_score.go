package maps

// --- Task 07: Score ----------------------------------------------------------
// Level: medium | Type: fix
//
// Score returns the score recorded for name and reports whether that name is
// known at all. A player who is known but has not scored yet is stored with a
// score of 0 - and that case is broken.
//
// Find the bug and fix it. Keep the signature.
func Score(scores map[string]int, name string) (int, bool) {
	v := scores[name]
	if v == 0 {
		return 0, false
	}
	return v, true
}
