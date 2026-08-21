package closures

import "testing"

// Shared test helpers for this topic. Nothing here reveals a solution.

func call(t *testing.T, f func() int) int {
	t.Helper()
	if f == nil {
		t.Fatal("got a nil function")
	}
	return f()
}

func call1(t *testing.T, f func(int) int, x int) int {
	t.Helper()
	if f == nil {
		t.Fatal("got a nil function")
	}
	return f(x)
}
