package maps

// --- Task 07: Score ----------------------------------------------------------
// Level: medium | Type: fix
//
// Score returns the score recorded for name and reports whether that name is
// known at all. A player who is known but has not scored yet is stored with a
// score of 0 - and that case is broken.
//
// Find the bug and fix it. Keep the signature.
//
// Interview note: "how do you tell a missing key from a key holding the zero
// value?" is asked in almost every Go interview, and this is the shape the bug
// takes in real code.
func Score(scores map[string]int, name string) (int, bool) {
	// The bug was testing the value against 0. A stored 0 is a real score, so
	// presence has to come from the second return value of the index expression.
	v, ok := scores[name]
	return v, ok
}
