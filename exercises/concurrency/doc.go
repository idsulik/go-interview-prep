// Package concurrency holds interview exercises about goroutines and channels:
// buffered versus unbuffered, closing, ranging, select, nil channels,
// timeout receive, close as broadcast, context cancellation, non-blocking send,
// and the two classic failure modes - leaking a goroutine and blocking forever.
//
//	make test TOPIC=concurrency
//	make test-race TOPIC=concurrency
//
// Every test in this package has a timeout, so a solution that deadlocks fails
// with an explanation instead of hanging.
//
// See README.md in this directory for the task list and hints, and
// ../../docs/theory/concurrency.md for the theory these tasks are built on.
package concurrency
