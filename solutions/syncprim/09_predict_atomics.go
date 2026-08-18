package syncprim

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// --- Task 09: predicting locks and atomics -----------------------------------
// Level: hard | Type: predict
//
// Same rules as task 08: work out exactly what snippet09 prints and write the
// lines into Answer09, in order.
//
// Do not change snippet09.
//
// Interview note: this covers what each atomic operation returns - the new value,
// the old value, or a bool - which is exactly the detail people get wrong under
// pressure, plus the order deferred unlocks run in.
var Answer09 = []string{
	// Add returns the new value, Swap returns the old one, CompareAndSwap returns a
	// bool - and deferred calls run last in, first out, so b is unlocked before a.
	"counter under the lock 1",
	"two read locks held at once",
	"add 5",
	"load 5",
	"cas true 9",
	"cas again false 9",
	"swap 9 1",
	"both locked",
	"unlocked b",
	"unlocked a",
}

func snippet09() {
	var mu sync.Mutex
	counter := 0

	mu.Lock()
	counter++
	fmt.Println("counter under the lock", counter)
	mu.Unlock()

	var rw sync.RWMutex
	rw.RLock()
	rw.RLock()
	fmt.Println("two read locks held at once")
	rw.RUnlock()
	rw.RUnlock()

	var n atomic.Int64
	fmt.Println("add", n.Add(5))
	fmt.Println("load", n.Load())
	fmt.Println("cas", n.CompareAndSwap(5, 9), n.Load())
	fmt.Println("cas again", n.CompareAndSwap(5, 11), n.Load())
	fmt.Println("swap", n.Swap(1), n.Load())

	func() {
		var a, b sync.Mutex

		a.Lock()
		defer func() { a.Unlock(); fmt.Println("unlocked a") }()

		b.Lock()
		defer func() { b.Unlock(); fmt.Println("unlocked b") }()

		fmt.Println("both locked")
	}()
}
