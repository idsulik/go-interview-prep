package stdlib

import "io"

// --- Task 03: Drain ----------------------------------------------------------
// Level: medium | Type: implement
//
// Read r until it has nothing left and return the bytes.
//
// Requirements:
//   - a successful end of input is not an error
//   - if a read fails after some bytes, return those bytes and the error
//   - Drain of an empty reader is a non-nil empty slice and a nil error
func Drain(r io.Reader) ([]byte, error) {
	// TODO: implement Drain
	return nil, nil
}
