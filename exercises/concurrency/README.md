# concurrency

Goroutines and channels: buffered versus unbuffered, who closes a channel and
when, `select`, nil channels, timeout receive, close as broadcast, cancellation
with `context.Context`, non-blocking send, and the two failure modes that matter
in production - leaking a goroutine and blocking forever.

```console
make test TOPIC=concurrency
make test-race TOPIC=concurrency
```

Every test in this topic has a timeout, so a solution that deadlocks fails with
an explanation instead of hanging your terminal.

Theory: [../../docs/theory/concurrency.md](../../docs/theory/concurrency.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `Generator` | easy | implement |
| 02 | `SumParallel` | easy | implement |
| 03 | `FanIn` | medium | implement |
| 04 | `FirstResult` | medium | implement |
| 05 | `WorkerPool` | hard | implement |
| 06 | `Squares` | easy | fix |
| 07 | `RaceWinner` | medium | fix |
| 08 | an unbuffered handoff | medium | predict |
| 09 | closed and nil channels | hard | predict |
| 10 | `ContextWorker` | medium | implement |
| 11 | `FetchWithTimeout` | easy | fix |
| 12 | `TrySend` | easy | implement |
| 13 | `RecvWithTimeout` | easy | implement |
| 14 | `MergeTwo` | medium | implement |
| 15 | `Kickoff` | medium | fix |
| 16 | a disabled select case | medium | predict |

## Hints

Open one only when you are stuck. They are kept here rather than in the task
files so you do not read them by accident.

<details>
<summary>01 Generator</summary>

Create the channel, start a goroutine, return the channel immediately. Put the
close in a `defer` inside the goroutine so it also covers `n <= 0`, where the loop
body never runs.
</details>

<details>
<summary>02 SumParallel</summary>

Give every worker its own slot in a preallocated slice of partial sums, then add
them up after `wg.Wait()`. Two goroutines adding into one shared variable is the
bug the race detector exists to find.
</details>

<details>
<summary>03 FanIn</summary>

One forwarding goroutine per input, a `sync.WaitGroup` counting them, and one
separate goroutine that waits and then closes the output. That closer is what
makes "no inputs at all" work without a special case.
</details>

<details>
<summary>04 FirstResult</summary>

`make(chan string, len(fns))`. With no buffer, every goroutine except the winner
parks on its send forever, because nobody will ever receive again.
</details>

<details>
<summary>05 WorkerPool</summary>

Send job *indexes* over a channel rather than values, and have each worker write
`results[i]`. The order comes out right for free, and no two workers ever touch
the same element. Close the index channel when the dispatch loop ends, then wait.
</details>

<details>
<summary>06 Squares</summary>

Who is supposed to close a channel, and what is a `range` over a channel waiting
for?
</details>

<details>
<summary>07 RaceWinner</summary>

The result is correct and it arrives quickly, so the bug is not about the value.
Count how many sends can ever complete on that channel.
</details>

<details>
<summary>08 an unbuffered handoff</summary>

An unbuffered send finishes when a receiver takes the value, but that does not
say which goroutine prints next. Follow the `ack` channel: each side is blocked
until the other one has done its part, which is why the output is predictable at
all.
</details>

<details>
<summary>09 closed and nil channels</summary>

Buffered values survive `close` and can still be received. After the buffer is
drained, receives return immediately with the zero value and `false`. Two channel
operations panic, with different messages. A nil channel is never ready in a
`select`, which is why `default` wins.
</details>

<details>
<summary>10 ContextWorker</summary>

One `for` / `select` loop with two cases: `<-ctx.Done()` and `v, ok := <-in`.
When `ok` is false the channel is closed. A `for v := range in` cannot see the
cancel while it is blocked on receive.
</details>

<details>
<summary>11 FetchWithTimeout</summary>

`defer cancel()` on the line after `WithTimeout`. Calling `cancel` only after a
successful fetch leaves the timer running when `fetch` returns an error - and
that is the path that happens all the time.
</details>

<details>
<summary>12 TrySend</summary>

`select { case ch <- v: return true; default: return false }`. `len(ch) < cap(ch)`
looks equivalent and is not: an unbuffered channel has length 0 and capacity 0
even when a receiver is already waiting.
</details>

<details>
<summary>13 RecvWithTimeout</summary>

`select` with the receive in one case and a timer in the other. `default` is
the wrong tool: it never waits, so a value that arrives a moment later is lost.
</details>

<details>
<summary>14 MergeTwo</summary>

One goroutine, one `select` on both inputs. When a receive returns `ok == false`,
set that channel variable to nil so its case is no longer ready. A nil input
starts that way and is already done; `range` over it would block forever.
</details>

<details>
<summary>15 Kickoff</summary>

How many receives can complete on that start channel? What unblocks every
receiver at once?
</details>

<details>
<summary>16 a disabled select case</summary>

A closed channel is always ready: first the leftover value, then zero/`false`.
A nil channel is never ready, so after `a = nil` only `b` and `default` remain.
`default` runs only when nobody else is ready.
</details>
