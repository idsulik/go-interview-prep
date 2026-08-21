package errors

// --- Task 07: Wrap -----------------------------------------------------------
// Level: medium | Type: fix
//
// Wrap annotates err with msg. The Error() text looks right, but the test
// fails: the original error is no longer detectable after wrapping.
//
// Find the bug and fix it. Keep the signature.
func Wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	return &wrapped{msg: msg, err: err}
}

type wrapped struct {
	msg string
	err error
}

func (w *wrapped) Error() string {
	return w.msg + ": " + w.err.Error()
}
