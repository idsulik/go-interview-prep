package errors

import stderrors "errors"

// --- Task 06: TimedOut -------------------------------------------------------
// Level: easy | Type: fix
//
// TimedOut reports whether err is a timeout. It works when err is ErrTimeout
// itself. The test fails once the timeout has been wrapped.
//
// Find the bug and fix it. Keep the signature and keep ErrTimeout.
//
// Interview note: == is the interface pair. Wrapping changes the type, so the
// sentinel no longer compares equal. errors.Is walks the chain.
var ErrTimeout = stderrors.New("timeout")

func TimedOut(err error) bool {
	return stderrors.Is(err, ErrTimeout)
}
