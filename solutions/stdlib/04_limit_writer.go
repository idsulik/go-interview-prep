package stdlib

import (
	"errors"
	"io"
)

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
//
// Interview note: this is io.LimitedReader in the other direction. The writer
// has to be a pointer so remaining is shared across Write calls after the
// value sits in an io.Writer. A follow-up is io.ErrShortWrite vs a custom error.
func LimitWriter(w io.Writer, n int) io.Writer {
	if n < 0 {
		n = 0
	}
	return &limitWriter{w: w, left: n}
}

var errLimit = errors.New("write limit reached")

type limitWriter struct {
	w    io.Writer
	left int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.left <= 0 {
		return 0, errLimit
	}
	if len(p) > l.left {
		p = p[:l.left]
		n, err := l.w.Write(p)
		l.left -= n
		if err == nil {
			err = errLimit
		}
		return n, err
	}
	n, err := l.w.Write(p)
	l.left -= n
	return n, err
}
