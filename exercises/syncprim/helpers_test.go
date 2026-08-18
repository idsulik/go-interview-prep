package syncprim

import (
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// Shared test helpers for this topic. Nothing here reveals a solution.

// runWithTimeout runs f in its own goroutine and fails the test if f has not
// returned in time. A copied WaitGroup or a lock that is never released shows up
// as "nothing happens", so the tests say so instead of hanging.
func runWithTimeout(t *testing.T, d time.Duration, what string, f func()) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()

	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s did not finish within %s: something is blocked forever. "+
			"A WaitGroup whose Done never reaches the original, or a lock that is never unlocked, will do this.", what, d)
	}
}

// hammer runs fn from `goroutines` goroutines, `each` times per goroutine, and
// waits for all of them.
func hammer(goroutines, each int, fn func(g, i int)) {
	var wg sync.WaitGroup
	start := make(chan struct{})

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start // line everyone up so the contention is real
			for i := 0; i < each; i++ {
				fn(g, i)
			}
		}()
	}

	close(start)
	wg.Wait()
}

// containsLockField reports whether v's struct type has a field whose type is a
// sync mutex, at any depth. Task 02 forbids one.
func containsLockField(v any) bool {
	return hasLock(reflect.TypeOf(v), 0)
}

func hasLock(t reflect.Type, depth int) bool {
	if t == nil || depth > 4 {
		return false
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return false
	}

	for i := 0; i < t.NumField(); i++ {
		ft := t.Field(i).Type
		name := ft.PkgPath() + "." + ft.Name()
		if strings.HasSuffix(name, "sync.Mutex") || strings.HasSuffix(name, "sync.RWMutex") {
			return true
		}
		if hasLock(ft, depth+1) {
			return true
		}
	}
	return false
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
