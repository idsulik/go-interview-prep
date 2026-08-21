package errors

// --- Task 01: NotFound -------------------------------------------------------
// Level: easy | Type: implement
//
// Return an error that reports that name was not found.
//
// Requirements:
//   - Error() is "<name> not found", e.g. "alice not found"
//   - NotFound("alice") is not nil
//   - a *NotFoundError extracted from the result has Name "alice"
//
// Interview note: error is an interface, so a tiny struct plus Error() is a
// real error type. Interviewers then ask errors.As, and whether you returned
// a pointer.
type NotFoundError struct {
	Name string
}

func (e *NotFoundError) Error() string {
	return e.Name + " not found"
}

func NotFound(name string) error {
	return &NotFoundError{Name: name}
}
