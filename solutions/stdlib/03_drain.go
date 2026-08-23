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
//
// Interview note: io.ReadAll is the stdlib answer. The interesting bit is EOF:
// Read returns n, io.EOF, and the caller must keep the n bytes and treat EOF
// as success. Returning the EOF itself is the classic off-by-error.
func Drain(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(r)
	if b == nil {
		b = []byte{}
	}
	return b, err
}
