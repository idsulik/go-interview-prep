# concurrency

Goroutines and channels: buffered versus unbuffered, who closes a channel and
when, `select`, nil channels, and the two failure modes that matter in production
- leaking a goroutine and blocking forever.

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

## Hints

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
