# errors

Sentinels, wrapping, custom error types, and panic/recover.

```console
make test TOPIC=errors
```

Theory: [../../docs/theory/errors.md](../../docs/theory/errors.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `NotFound` | easy | implement |
| 02 | `Cause` | medium | implement |
| 03 | `Annotate` | medium | implement |
| 04 | `Run` | hard | implement |
| 05 | `Join` | medium | implement |
| 06 | `TimedOut` | easy | fix |
| 07 | `Wrap` | medium | fix |
| 08 | wrapping | easy | predict |
| 09 | defer and recover | hard | predict |

## Hints

Open one only when you are stuck. They are kept here rather than in the task
files so you do not read them by accident.

<details>
<summary>01 NotFound</summary>

`error` is an interface. A struct with an `Error() string` method satisfies it.
Return a pointer so `errors.As` can extract `*NotFoundError`.
</details>

<details>
<summary>02 Cause</summary>

`errors.Unwrap` returns the next error, or nil when there is no chain. Loop
until the next one is nil, and return the last non-nil.
</details>

<details>
<summary>03 Annotate</summary>

`fmt.Errorf("%s: %w", msg, err)` both formats the message and keeps the chain.
`%v` prints the text and drops the identity. A nil `err` should not be wrapped.
</details>

<details>
<summary>04 Run</summary>

`defer` + `recover()`. If the recovered value implements `error`, return it;
otherwise `fmt.Errorf("%v", v)`. Named results make it easy to overwrite `err`
from the deferred function.
</details>

<details>
<summary>05 Join</summary>

`errors.Join` is the stdlib version and is allowed. Nil inputs are skipped, and
the empty join is nil. `errors.Is` on the result walks every joined error.
</details>

<details>
<summary>06 TimedOut</summary>

`==` compares two interface values. Wrapping produces a different type, so
identity fails. Which helper walks a chain?
</details>

<details>
<summary>07 Wrap</summary>

`Error()` is only the string. The chain is a method named `Unwrap`. Without it,
`errors.Is` cannot see past your wrapper. `%w` does that for you.
</details>

<details>
<summary>08 wrapping</summary>

`==` is the two-word interface pair. `%w` stores the original, and `errors.Is`
walks it. `errors.New` allocates a new sentinel each call, so two "gone"
strings are not the same error.
</details>

<details>
<summary>09 defer and recover</summary>

Defers run last-in first-out. `recover` only stops a panic when it is called
directly from a deferred function. Later defers still run; code after `panic`
does not.
</details>
