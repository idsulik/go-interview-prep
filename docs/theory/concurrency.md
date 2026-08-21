# Theory: goroutines and channels

Try to answer before you unfold, then go do the tasks in
[exercises/concurrency](../../exercises/concurrency).

### What does an unbuffered channel guarantee?

<details>
<summary>Answer</summary>

A send completes only when a receiver has taken the value: the two goroutines
rendezvous, and there is a happens-before edge between them.

What it does *not* guarantee is what either goroutine does next. Both become
runnable, and the scheduler decides the order. That is why "unbuffered means the
output is deterministic" is wrong, and why task 08 needs an explicit
acknowledgement channel to be predictable.
</details>

### When should a channel be buffered?

<details>
<summary>Answer</summary>

When you know how many sends must be able to complete without a receiver. Two
honest reasons: a fixed number of results where only some will be read (the
"first response wins" pattern - the buffer is what stops the losers leaking), and
smoothing a known burst.

A buffer chosen by feel to "make it faster" usually hides a design problem, and it
converts a deadlock into a silent backlog.
</details>

### Who closes a channel, and what does closing mean?

<details>
<summary>Answer</summary>

The sender, always - closing means "no more values are coming", which only the
sender knows. Never the receiver, and never one of several senders.

After close: receives drain the buffer and then return the zero value with
`ok == false`, a `range` loop ends, a send panics with `send on closed channel`,
and a second close panics with `close of closed channel`.

With multiple senders, use a separate `done` channel or a `sync.WaitGroup` plus one
closer goroutine.
</details>

### How do you wake many goroutines at once?

<details>
<summary>Answer</summary>

Close a channel. Every receive on a closed channel completes immediately, so one
`close` releases every waiter. A send wakes only one receiver; that is why
Kickoff hangs for `n > 1` when the start signal is a send.

Closing twice panics (`close of closed channel`), so the closer fires once. This
use of close is a broadcast, not "no more values are coming" - same mechanism,
different intent.
</details>

### What happens on a nil channel?

<details>
<summary>Answer</summary>

Sends and receives block forever, and closing one panics. In a `select`, a nil
channel case is simply never ready - which is genuinely useful: setting a channel
variable to nil disables its case, the standard way to stop selecting on an input
that is finished.
</details>

### How does `select` choose among ready cases?

<details>
<summary>Answer</summary>

Uniformly at random among all ready cases, so no case can starve another. If none
are ready and there is a `default`, that runs; without a `default`, `select`
blocks. An empty `select{}` blocks forever.

Random choice means you cannot express priority directly; you fake it with a
nested non-blocking `select` on the high-priority channel first.
</details>

### How do you send or receive without blocking?

<details>
<summary>Answer</summary>

Give `select` a `default`. If no other case is ready, `default` runs immediately:

```go
select {
case ch <- v:
    return true
default:
    return false
}
```

The same shape works for a receive. A full buffer and an unbuffered channel with
no receiver are the same thing from `select`'s point of view: the send is not
ready.

Do not write `len(ch) < cap(ch)` instead. An unbuffered channel has `len` 0 and
`cap` 0 even when a receiver is already waiting, so that check drops a send that
would have succeeded. The idiom is used for metrics, rate limiting, and any
"drop if busy" path that must not stall the caller.
</details>

### How do you receive from a channel with a timeout?

<details>
<summary>Answer</summary>

`select` with the receive in one case and a timer in the other:

```go
select {
case v := <-ch:
    return v, true
case <-time.After(d):
    return 0, false
}
```

`default` is the wrong tool: it never waits, so it is a non-blocking receive,
not a timeout. `time.After` is fine when you return either way; in a loop, use
`time.NewTimer` and `Stop` the loser so timers do not accumulate.

If both the value and the timer are ready, `select` picks at random - a zero
timeout is not "prefer the value".
</details>

### What is a goroutine leak, and how do you find one?

<details>
<summary>Answer</summary>

A goroutine blocked forever on a channel operation nobody will ever complete. It
is never collected - the garbage collector cannot know it will not wake - so its
stack and everything it references stay alive.

Find it with `runtime.NumGoroutine()` in tests, `/debug/pprof/goroutine?debug=1`
in production, or a goroutine-count dashboard that only ever climbs. Prevent it by
answering, for every goroutine you start, "what makes this one return?"
</details>

### When does the runtime detect a deadlock?

<details>
<summary>Answer</summary>

Only when *every* goroutine is asleep: then it throws
`fatal error: all goroutines are asleep - deadlock!`. If one goroutine is still
running - a background ticker, an HTTP server - the deadlock is invisible and your
program just stops making progress.

That is why the tests in this topic have their own timeouts.
</details>

### `sync.WaitGroup`: what are the rules?

<details>
<summary>Answer</summary>

Call `Add` before starting the goroutine, never inside it - otherwise `Wait` may
see a counter of zero and return before anything has run. Call `Done` exactly once
per `Add`, ideally with `defer`. Never copy a WaitGroup: pass `*sync.WaitGroup`, and
let `go vet` check that for you.

Since Go 1.25 there is also `wg.Go(f)`, which does the `Add`/`Done` pairing for you.
</details>

### Since Go 1.22, what changed about loop variables?

<details>
<summary>Answer</summary>

Each iteration gets a fresh copy of the loop variable, so `for _, v := range s { go
func(){ use(v) }() }` now captures what you meant. Before 1.22 every goroutine
shared one variable and typically saw the last element.

Worth knowing both: interview questions and older code are full of the explicit
`go func(v T){...}(v)` workaround, and a module declaring an older `go` version in
`go.mod` keeps the old behaviour.
</details>

### How do you stop a goroutine?

<details>
<summary>Answer</summary>

You do not - you ask it to stop, and it has to cooperate. Close a `done` channel or
cancel a `context.Context`, and have the goroutine select on it. There is no kill,
no priority, no identity you can hold.

`context.WithCancel` / `WithTimeout` / `WithDeadline` all return a child and a
`cancel` function. Cancelling the parent cancels the children. The child is what
you pass into the goroutine; the goroutine's loop looks like:

```go
for {
    select {
    case <-ctx.Done():
        return
    case v, ok := <-in:
        if !ok {
            return
        }
        // work
    }
}
```

Always `defer cancel()` immediately after the `With*` call, even if you think the
timeout will fire first. Forgetting it leaks the timer until the deadline, which
is a real production bug and the `lostcancel` vet check. `cancel` is idempotent.

Which means every blocking operation inside a long-lived goroutine needs a
cancellation path, or you have built a leak.
</details>

### Unbuffered channel or mutex - how do you choose?

<details>
<summary>Answer</summary>

Channels for transferring ownership of data or coordinating stages of work; mutexes
for protecting state that several goroutines read and write in place.

"Share memory by communicating" is the slogan, but a counter behind a mutex is
clearer and faster than a counter behind a channel. Interviewers like hearing that
you would not use a channel for that.
</details>
