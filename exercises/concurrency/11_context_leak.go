package concurrency

import (
	"context"
	"time"
)

// --- Task 11: FetchWithTimeout -----------------------------------------------
// Level: easy | Type: fix
//
// FetchWithTimeout derives a child context that times out after `timeout`,
// calls fetch with that child, and returns whatever fetch returns. The result
// is correct, and a successful fetch even cancels the child.
//
// The tests still fail when fetch returns an error: the derived context is
// still running after FetchWithTimeout has returned.
//
// Find the bug and fix it. Keep the signature, keep WithTimeout, and keep
// calling fetch with the derived context.
func FetchWithTimeout(parent context.Context, timeout time.Duration, fetch func(context.Context) (string, error)) (string, error) {
	ctx, cancel := context.WithTimeout(parent, timeout)

	s, err := fetch(ctx)
	if err != nil {
		return "", err
	}
	cancel()
	return s, nil
}
