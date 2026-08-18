# Theory: sync and atomic

Try to answer before you unfold, then go do the tasks in
[exercises/syncprim](../../exercises/syncprim).

### What exactly is a data race?

<details>
<summary>Answer</summary>

Two goroutines accessing the same memory location concurrently, with at least one
of them writing, and no synchronisation ordering the two accesses. The Go memory
model says a program with a data race has undefined behaviour - not "an occasional
wrong number", but no guarantees at all.

Note that a read racing with a write is a race too, which is why the getter needs
the lock as much as the setter.
</details>

### Why isn't `n++` atomic?

<details>
<summary>Answer</summary>

It is a load, an add and a store. Two goroutines can both load 5, both compute 6,
and both store 6 - one increment vanishes. On some architectures a wider type can
even tear, so a reader observes a value that was never written.

Fix with a mutex or with `sync/atomic`.
</details>

### `Mutex` or `RWMutex`?

<details>
<summary>Answer</summary>

`RWMutex` lets many readers hold the lock at once, but `RLock`/`RUnlock` do more
bookkeeping than `Lock`/`Unlock`, and the reader counter itself becomes a
contention point across many cores. It pays off when reads clearly dominate and
the critical section is long enough to matter.

Default to `Mutex`; reach for `RWMutex` with a measurement in hand. Also: Go's
RWMutex is not reentrant and a blocked writer stops new readers, so recursive
`RLock` in the same call chain can deadlock.
</details>

### Why must you never copy a mutex or a WaitGroup?

<details>
<summary>Answer</summary>

The copy has its own independent state. Copy a locked mutex and you get a second
lock that protects nothing; copy a WaitGroup and `Done` decrements a counter
nobody is waiting on, so `Wait` never returns.

It happens through value receivers, passing by value, and copying a struct that
embeds one. `go vet`'s copylocks check catches all three - and note that plain
`go test` does not run that check, so CI needs an explicit `go vet`.
</details>

### What does `sync.Once` guarantee?

<details>
<summary>Answer</summary>

The function runs exactly once per Once value, every caller blocks until that run
finishes, and everything the function wrote is visible to every caller afterwards -
that happens-before edge is the part a hand-rolled boolean flag gets wrong.

Two sharp edges: the state is per Once value, not per function, so a later `Do`
with a different function is a no-op; and a Once whose function panicked still
counts as done, so nothing will ever run through it again.
</details>

### When is `sync/atomic` better than a mutex?

<details>
<summary>Answer</summary>

For a single word of state - a counter, a flag, a pointer swap - atomics avoid the
lock entirely and are considerably cheaper. For anything involving two or more
pieces of state that must agree, a mutex is the only correct choice.

Prefer the typed API (`atomic.Int64`, `atomic.Bool`, `atomic.Pointer[T]`) over the
old function form: it cannot be mixed up with a non-atomic access and it enforces
alignment.
</details>

### How do you implement "store this value only if it is larger"?

<details>
<summary>Answer</summary>

A compare-and-swap retry loop:

```go
for {
	current := g.v.Load()
	if v <= current {
		return false
	}
	if g.v.CompareAndSwap(current, v) {
		return true
	}
}
```

A load followed by a store is not atomic - another goroutine can store a larger
value in between and this one would clobber it. A failed CAS means the value moved,
so look again. This shape is the whole answer to "how do you build a lock-free
maximum?"
</details>

### What is `sync.Map` for?

<details>
<summary>Answer</summary>

A map tuned for the case where entries are written once and then read many times by
many goroutines, on largely disjoint keys - it avoids a single contended lock by
keeping a read-mostly copy.

It is not a general replacement for a mutex-guarded map: the API is untyped and
awkward, and for read-modify-write patterns it is slower. If you cannot state why
your workload matches its niche, use a plain map plus `RWMutex`.
</details>

### What is `sync.Pool` for, and what is the catch?

<details>
<summary>Answer</summary>

Reusing short-lived allocations to take pressure off the garbage collector - byte
buffers being the classic case.

The catch: the pool may drop anything at any time, so it is a cache and never a
resource manager. Objects come back dirty, so you must reset them, and putting back
a buffer you still hold a reference to is a beautiful source of corruption.
</details>

### What does `sync.Cond` solve that a channel does not?

<details>
<summary>Answer</summary>

Waiting for a *predicate* over shared state that is already protected by a mutex,
with the option to wake one waiter or all of them. The pattern is always
`for !condition { c.Wait() }` - a loop, because `Wait` can return without the
condition holding.

In practice most Go code uses channels instead, and being able to say "Cond exists,
here is when it fits, and I would still reach for a channel" is a good answer.
</details>

### The race detector - what does it and doesn't it do?

<details>
<summary>Answer</summary>

`go test -race` instruments memory accesses and reports races it actually observes
at runtime, with both stacks. It is precise: what it reports is real.

But it only sees code paths that execute, so it cannot prove the absence of races,
and it costs roughly 5-10x CPU and more memory. Run it in CI over the whole test
suite - which is exactly what `make verify` does here.
</details>
