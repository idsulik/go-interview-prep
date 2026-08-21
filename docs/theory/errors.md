# Theory: errors

Try to answer before you unfold, then go do the tasks in
[exercises/errors](../../exercises/errors) - the ones marked `predict` check
the same knowledge with real code.

### What is an `error`?

<details>
<summary>Answer</summary>

An interface with one method: `Error() string`. Any type that implements it is
an error. `nil` is the only "no error" value, and it is a nil *interface*.

That is why `var err *MyError; return err` is a bug: the interface has a type,
so `err != nil` is true. Return the untyped `nil`.
</details>

### Sentinel or custom type?

<details>
<summary>Answer</summary>

A sentinel is a package-level `var ErrX = errors.New("...")` that callers
compare with `errors.Is`. Use it for a small closed set of conditions
(`io.EOF`, `sql.ErrNoRows`).

A custom type carries data: a path, a status code, a name. Callers extract it
with `errors.As`. If you need both identity and fields, put an `Is` method on
the type or wrap a sentinel.
</details>

### Why does `err == ErrTimeout` fail after wrapping?

<details>
<summary>Answer</summary>

`==` on interfaces compares the (type, value) pair. Wrapping produces a
different type, so the sentinel is no longer equal.

`errors.Is(err, ErrTimeout)` walks the chain (and `Is` methods, and joined
errors). That is the comparison you want almost everywhere.
</details>

### `%w` or `%v`?

<details>
<summary>Answer</summary>

`fmt.Errorf("load: %w", err)` wraps: the text includes `err`, and `errors.Is` /
`errors.As` can still see it. `%v` (or `err.Error()` concatenated into a new
string) keeps the text and drops the chain.

Never wrap a nil error: `fmt.Errorf("%w", nil)` is a non-nil error that
unwraps to nil. Check first and return nil.
</details>

### `errors.Is` versus `errors.As`?

<details>
<summary>Answer</summary>

`Is` asks "is this the same condition?": it compares against a sentinel, or
calls an `Is` method. `As` asks "is there a value of this type in the chain?"
and writes it into a pointer.

`Is` is for sentinels. `As` is for custom types. Both walk wraps and joins.
</details>

### How do you walk a chain yourself?

<details>
<summary>Answer</summary>

`errors.Unwrap(err)` returns the next error, or nil. Loop until nil and you
have the cause. Prefer `Is`/`As` in real code: they know about `Is`/`As`
methods and `Join`, which a hand-rolled Unwrap loop does not.
</details>

### Panic or `error`?

<details>
<summary>Answer</summary>

Return an `error` for anything a caller might handle. Panic for bugs: index
out of range, "can't happen" invariants. Recover at a boundary (HTTP handler,
worker) so one panic does not kill the process.

`panic(err)` as control flow is the thing interviewers want you to refuse. It
skips `defer` that is not already on the stack in the way you think, and it
does not compose.
</details>

### What is the order of `defer`, `panic`, and `recover`?

<details>
<summary>Answer</summary>

Defers on a function run last-in first-out when it returns *or* panics.
`recover` returns the panic value only when it is called directly from a
deferred function; elsewhere it is nil. After a successful recover, the
remaining defers still run, then the function returns normally.

Code after `panic(...)` in that function does not run.
</details>

### What does `errors.Join` do?

<details>
<summary>Answer</summary>

It combines several errors into one. Nil arguments are skipped; joining
nothing (or only nils) returns nil. `errors.Is` / `As` on the result inspect
every joined error.

Use it when several things failed and you do not want to pick a winner. A
single concatenated string is not a join.
</details>
