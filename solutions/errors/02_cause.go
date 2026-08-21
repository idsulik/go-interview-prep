package errors

import stderrors "errors"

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
//
// Interview note: this is errors.Unwrap in a loop. The follow-up is errors.Is,
// which walks the same chain and also handles Is methods and joined errors.
func Cause(err error) error {
	for {
		inner := stderrors.Unwrap(err)
		if inner == nil {
			return err
		}
		err = inner
	}
}
