package errors

// --- Task 02: Cause ----------------------------------------------------------
// Level: medium | Type: implement
//
// Return the innermost error in a chain: keep walking until the next error is
// nil. An error with no chain is returned as-is.
//
// Requirements:
//   - Cause(nil) is nil
//   - Cause(err) is err when err has no inner error
//   - a chain of three returns the last error
func Cause(err error) error {
	// TODO: implement Cause
	return nil
}
