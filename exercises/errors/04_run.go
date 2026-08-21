package errors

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
func Run(f func() error) error {
	// TODO: implement Run
	return nil
}
