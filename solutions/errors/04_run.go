package errors

import "fmt"

// --- Task 04: Run ------------------------------------------------------------
// Level: hard | Type: implement
//
// Call f and return its error. If f panics, return an error instead of
// panicking.
//
// Requirements:
//   - if f returns nil or an error, Run returns that value
//   - if f panics with an error value, Run returns that error
//   - if f panics with anything else, Run returns an error whose Error() is
//     the panic value formatted with %v
//   - Run itself must not panic
//
// Interview note: recover only works inside a deferred function. A named
// result lets the defer overwrite the return. panic(err) as control flow is
// the follow-up they should refuse.
func Run(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
				return
			}
			err = fmt.Errorf("%v", r)
		}
	}()
	return f()
}
