package errors

import "fmt"

// --- Task 03: Annotate -------------------------------------------------------
// Level: medium | Type: implement
//
// Return err annotated with msg. The original error must still be detectable:
// a check that succeeded for err must still succeed for the result.
//
// Requirements:
//   - Annotate(nil, msg) is nil
//   - Annotate(err, "save").Error() is "save: " followed by err.Error()
//
// Interview note: %w is what keeps the chain. %v and err.Error() produce the
// same text and drop the identity, which is why errors.Is then fails.
func Annotate(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}
