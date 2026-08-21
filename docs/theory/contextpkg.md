# Theory: context

Try to answer before you unfold, then go do the tasks in
[exercises/contextpkg](../../exercises/contextpkg). Starting a worker that
selects on `ctx.Done()` is in
[exercises/concurrency](../../exercises/concurrency); this sheet is the
`context` API itself.

### What is `context.Context` for?

<details>
<summary>Answer</summary>

A value that carries a deadline, a cancellation signal, and an optional bag of
request-scoped data across API boundaries. It is the first argument of almost
every function that does I/O or waits.

It is not a general-purpose bag for configuration, and it is not how you pass
optional parameters. Cancellation and deadlines are the real job; `WithValue`
is the exception that people overuse.
</details>

### `Background` or `TODO`?

<details>
<summary>Answer</summary>

`Background` is the root of a request or a `main`. `TODO` is a placeholder
when you do not yet know which context to pass - it is a search term, not a
behaviour.

Both are never cancelled and have no deadline. Do not start a new
`Background` in the middle of a request: you have just disconnected that call
from the caller's cancel.
</details>

### Who calls `cancel`, and what happens if you forget?

<details>
<summary>Answer</summary>

The function that created the derived context. `WithCancel`, `WithTimeout` and
`WithDeadline` all return a `CancelFunc`. Call it when the work is done, even
on the success path, ideally with `defer`.

Forgetting it leaks: `WithTimeout` keeps a timer goroutine until the deadline.
`FetchWithTimeout` in the concurrency topic is that bug.
</details>

### What do `Done` and `Err` tell you?

<details>
<summary>Answer</summary>

`Done` is a closed channel when the context is finished. Receiving from it
waits; a closed channel is immediately ready. `Err` is `nil` until then, then
`Canceled` or `DeadlineExceeded`.

`Err()` is safe to call without waiting: a non-nil result means it is already
done. That is the check `Run` needs before starting work.
</details>

### Does cancelling a child cancel the parent?

<details>
<summary>Answer</summary>

No. Cancel walks down the tree, never up. A parent cancel stops every child; a
child cancel is local.

That is why `WithCancel(parent)` is how you add a local stop without giving
callees the ability to abort the whole request.
</details>

### Why is `WithValue` a last resort?

<details>
<summary>Answer</summary>

Values are not typed, they are not documented in the signature, and two
packages can collide on the same key if the key is a string. The idiomatic key
is an unexported type in the package that sets the value.

Use it for request-scoped data that cannot reasonably be a parameter: a trace
id, a logger already bound to the request. Do not use it for an optional
`userID` that every callee should have seen in the function signature.
</details>

### Should you store a context on a struct?

<details>
<summary>Answer</summary>

Almost never. Pass it as the first argument so each call has a clear lifetime.
A context on a struct is usually the wrong lifetime: the struct outlives the
request, and later methods silently use a cancelled ctx.

The exception is a worker whose whole existence *is* that context: the field
is then the worker's lifetime, not "a request I handled earlier".
</details>

### `Canceled` or `DeadlineExceeded`?

<details>
<summary>Answer</summary>

`Canceled` means someone called `cancel` (or a parent did). `DeadlineExceeded`
means the timer fired. Both close `Done`. Use `errors.Is`, not `==`, if the
error might have been wrapped on the way out.
</details>
