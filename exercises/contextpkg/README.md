# contextpkg

Cancellation, deadlines, parent/child trees, and the limits of `WithValue`.
(Starting a worker that respects `ctx` is in
[concurrency](../concurrency) — this topic is the `context` API itself.)

```console
make test TOPIC=contextpkg
make test-race TOPIC=contextpkg
```

Theory: [../../docs/theory/contextpkg.md](../../docs/theory/contextpkg.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `UntilDone` | easy | implement |
| 02 | `Remaining` | medium | implement |
| 03 | `StringValue` | medium | implement |
| 04 | `Either` | hard | implement |
| 05 | `Run` | medium | implement |
| 06 | `Await` | easy | fix |
| 07 | `Child` | medium | fix |
| 08 | cancel and Err | easy | predict |
| 09 | parent, child, and values | hard | predict |

## Hints

Open one only when you are stuck. They are kept here rather than in the task
files so you do not read them by accident.

<details>
<summary>01 UntilDone</summary>

`ctx.Done()` is closed exactly when the context is finished. A receive on a
closed channel returns immediately. `ctx.Err()` is why it finished.
</details>

<details>
<summary>02 Remaining</summary>

`Deadline` returns a `time.Time` and whether one was set. `time.Until` is the
duration from now to that instant. No deadline means the boolean is false.
</details>

<details>
<summary>03 StringValue</summary>

`Value` returns `any`. A type assertion to `string` with comma-ok tells you
whether that key held a string. Missing and wrong-type both fail the assertion.
</details>

<details>
<summary>04 Either</summary>

Derive from one parent so its cancel is inherited, then watch the other `Done`
in a goroutine. The goroutine must also wait on the result, or `cancel()`
cannot stop it.
</details>

<details>
<summary>05 Run</summary>

If `ctx.Err()` is already set, return it. Otherwise call `f`. Checking only
after `f` returns is too late for "do not call f".
</details>

<details>
<summary>06 Await</summary>

`default` in a `select` runs when nothing else is ready. What does that do on
a context that is still live?
</details>

<details>
<summary>07 Child</summary>

`WithCancel` takes the parent that should be able to stop the child. Which
context did the code pass in?
</details>

<details>
<summary>08 cancel and Err</summary>

`Err()` is nil until the context is done. After `cancel`, it is
`context.Canceled`, and `Done` is closed so the receive in `select` succeeds.
A second `cancel` is a no-op.
</details>

<details>
<summary>09 parent, child, and values</summary>

`WithValue` returns a new context; the parent you cancelled does not hold the
value. Cancelling a parent cancels every child. Cancelling a child does not
cancel the parent.
</details>
