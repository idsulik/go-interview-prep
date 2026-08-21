package contextpkg

import "context"

// --- Task 05: Run ------------------------------------------------------------
// Level: medium | Type: implement
//
// Call f and return what it returns, unless ctx is already done: then do not
// call f at all.
//
// Requirements:
//   - a done ctx returns ctx.Err() and f is not called
//   - a live ctx calls f once and returns its error, including nil
//   - ctx and f are never nil
//
// Interview note: check Err before the work, not after. "Respect the context"
// in production often also means passing ctx into f, which is a follow-up.
func Run(ctx context.Context, f func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return f()
}
