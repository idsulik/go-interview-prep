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
//
// Interview note: a type assertion to *T can succeed and still give you nil.
// Comma-ok answers "was it this type?"; it does not answer "is there a value?".
func IntValue(v any) (int, bool) {
	if n, ok := v.(int); ok {
		return n, true
	}
	p, ok := v.(*int)
	if !ok || p == nil {
		return 0, false
	}
	return *p, true
}
