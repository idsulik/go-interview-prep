package errors

import stderrors "errors"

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
//
// Interview note: errors.Join is the stdlib answer. The interesting bit is
// that Is walks every joined error, which a string-concatenated message does
// not.
func Join(errs ...error) error {
	return stderrors.Join(errs...)
}
