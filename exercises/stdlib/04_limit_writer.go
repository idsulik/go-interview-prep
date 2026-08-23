package stdlib

import "io"

// --- Task 04: LimitWriter ----------------------------------------------------
// Level: hard | Type: implement
//
// Return a writer that writes at most n bytes to w and then rejects further
// data.
//
// Requirements:
//   - a Write that fits entirely is passed through; n is reduced by what was written
//   - a Write that would exceed the remainder writes only the remainder and
//     returns that count plus a non-nil error
//   - once the remainder is 0, Write returns 0 and a non-nil error
//   - n <= 0 means every Write returns 0 and a non-nil error
func LimitWriter(w io.Writer, n int) io.Writer {
	// TODO: implement LimitWriter
	return nil
}
