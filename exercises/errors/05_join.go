package errors

// --- Task 05: Join -----------------------------------------------------------
// Level: medium | Type: implement
//
// Combine errs into one error. Each non-nil argument must still be detectable
// on the result.
//
// Requirements:
//   - Join() and Join(nil, nil) return nil
//   - nil arguments are ignored
//   - a single non-nil argument remains detectable on the result
func Join(errs ...error) error {
	// TODO: implement Join
	return nil
}
