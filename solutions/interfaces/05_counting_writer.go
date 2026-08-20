package interfaces

import "io"

// --- Task 05: CountingWriter -------------------------------------------------
// Level: medium | Type: implement
//
// Wrap w so that every Write goes through to it, and count how many bytes were
// accepted. Return the wrapper as an io.Writer and a pointer to the running
// total, which starts at 0.
//
// Requirements:
//   - Write on the wrapper must write to w and add the returned n to the counter
//   - the same *int is updated by every Write, including short writes
//   - if w.Write returns an error, forward it
//   - do not assume w is a *bytes.Buffer; the tests use more than one type
//
// Interview note: the wrapper is a pointer so that Write can mutate the
// counter after the value is stored in an io.Writer. Returning a struct by
// value would make every Write see a copy.
func CountingWriter(w io.Writer) (io.Writer, *int) {
	cw := &countingWriter{w: w}
	return cw, &cw.n
}

type countingWriter struct {
	w io.Writer
	n int
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += n
	return n, err
}
