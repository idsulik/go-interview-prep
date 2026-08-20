package interfaces

// --- Task 02: IntValue -------------------------------------------------------
// Level: medium | Type: implement
//
// Extract an int from v. Accept a concrete int or a *int.
//
// Requirements:
//   - IntValue(42) is 42, true
//   - IntValue((*int)(nil)) is 0, false
//   - IntValue(nil) is 0, false
//   - other types (int64, string, *string) are 0, false
func IntValue(v any) (int, bool) {
	// TODO: implement IntValue
	return 0, false
}
