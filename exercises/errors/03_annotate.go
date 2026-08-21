package errors

// --- Task 03: Annotate -------------------------------------------------------
// Level: medium | Type: implement
//
// Return err annotated with msg. The original error must still be detectable:
// a check that succeeded for err must still succeed for the result.
//
// Requirements:
//   - Annotate(nil, msg) is nil
//   - Annotate(err, "save").Error() is "save: " followed by err.Error()
func Annotate(err error, msg string) error {
	// TODO: implement Annotate
	return nil
}
