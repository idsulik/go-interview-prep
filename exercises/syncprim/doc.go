// Package syncprim holds interview exercises about the sync package and the
// atomic package: Mutex and RWMutex, atomic counters, Once, and the two bugs
// interviewers care about most - an unsynchronised shared variable, and a lock
// or a WaitGroup accidentally copied by value.
//
//	make test TOPIC=syncprim
//	make test-race TOPIC=syncprim
//
// Some tasks here only fail under the race detector, so run test-race as well.
//
// See README.md in this directory for the task list and hints, and
// ../../docs/theory/syncprim.md for the theory these tasks are built on.
package syncprim
