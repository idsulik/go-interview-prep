# syncprim

`sync` and `sync/atomic`: `Mutex`, `RWMutex`, atomic counters, `Once`, and the
two bugs interviewers care about most - an unsynchronised shared variable, and a
lock or `WaitGroup` accidentally copied by value.

```console
make test TOPIC=syncprim
make test-race TOPIC=syncprim
```

Task 06 is mainly about the race detector, so do run `test-race` here.

Theory: [../../docs/theory/syncprim.md](../../docs/theory/syncprim.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `SafeCounter` | easy | implement |
| 02 | `AtomicGauge` | easy | implement |
| 03 | `Cache` | medium | implement |
| 04 | `Lazy` | medium | implement |
| 05 | `Group` | hard | implement |
| 06 | `Tally` | easy | fix |
| 07 | `SumAll` | medium | fix |
| 08 | `sync.Once` | medium | predict |
| 09 | locks and atomics | hard | predict |

## Hints

<details>
<summary>01 SafeCounter</summary>

A `sync.Mutex` as the first field, an `int` next to it, pointer receivers
throughout. `Value` needs the lock too: a read racing with a write is still a
data race, even though it changes nothing.
</details>

<details>
<summary>02 AtomicGauge</summary>

`atomic.Int64` gives you `Add`, `Load`, `Store`, `Swap` and `CompareAndSwap`.
`SetIfGreater` cannot be a load followed by a store - another goroutine can slip
in between. Loop: load, compare, `CompareAndSwap`, and try again if the swap
failed.
</details>

<details>
<summary>03 Cache</summary>

`RLock` for `Get`, `Len` and collecting the keys; `Lock` for `Set` and `Delete`.
Sort the keys after releasing the lock - sorting touches no shared state, so
there is no reason to make other goroutines wait for it.
</details>

<details>
<summary>04 Lazy</summary>

`sync.Once` for the computation. `Done` cannot read a plain bool that the Once's
function writes - that is a data race - so make the flag atomic.
</details>

<details>
<summary>05 Group</summary>

One `sync.Once` per key, stored in a map behind a mutex. Hold the mutex only long
enough to find or create the key's entry, then release it and run the Once. That
is what keeps a slow key from blocking every other key.
</details>

<details>
<summary>06 Tally</summary>

`n++` is a load, an add and a store. Two goroutines can interleave those three
steps so that one increment disappears. Either serialise the whole thing, or use
an atomic.
</details>

<details>
<summary>07 SumAll</summary>

Look at how `work` receives the WaitGroup. `make vet-exercises` will point
straight at it, and the message names the exact mechanism.
</details>

<details>
<summary>08 sync.Once</summary>

Once is per Once value, not per function. Once it has fired, every later `Do` is
a no-op regardless of which function you pass. And a Once whose function panicked
still counts as done.
</details>

<details>
<summary>09 locks and atomics</summary>

`Add` returns the new value, `Swap` returns the old one, `CompareAndSwap` returns
a bool and only succeeds if the current value still matches. Deferred calls run
last in, first out.
</details>
