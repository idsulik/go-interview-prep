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
type NotFoundError struct {
	Name string
}

func (e *NotFoundError) Error() string {
	// TODO: implement NotFoundError.Error
	return ""
}

func NotFound(name string) error {
	// TODO: implement NotFound
	return nil
}
