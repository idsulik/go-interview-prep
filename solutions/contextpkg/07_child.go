package contextpkg

import "context"

// --- Task 07: Child ----------------------------------------------------------
// Level: medium | Type: fix
//
// Child should return a cancellable context that stops when parent stops, and a
// function that stops only the child. The implementation compiles and the child
// can be cancelled on its own, but cancelling the parent leaves the child
// running.
//
// Find the bug and fix it. Keep the signature.
//
// Interview note: WithCancel(Background()) starts a new tree. The parent is
// never an ancestor, so its cancel cannot reach the child. Pass parent in.
func Child(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithCancel(parent)
}
