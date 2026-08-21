# Theory: closures

Try to answer before you unfold, then go do the tasks in
[exercises/closures](../../exercises/closures) - the ones marked `predict`
check the same knowledge with real code.

### What is a closure?

<details>
<summary>Answer</summary>

A function value that refers to variables from the enclosing scope. Those
variables live as long as the function does, even after the outer function
has returned.

`Counter` returning `func() int` that increments a local `n` is the usual
picture: each call to `Counter()` has its own `n`.
</details>

### When are `defer` arguments evaluated?

<details>
<summary>Answer</summary>

When the `defer` statement runs, not when the deferred function later runs.

`defer fmt.Println(n)` snapshots `n` now. `defer func() { fmt.Println(n) }()`
reads `n` later. Defers themselves still run last-in first-out.
</details>

### Can a deferred function change the return value?

<details>
<summary>Answer</summary>

Only a named result. `return n` copies `n` into the return slot, then defers
run, then the function actually returns that slot. Incrementing the parameter
`n` afterwards does nothing the caller can see.

```go
func Finish(n int) (out int) {
    out = n
    defer func() { out++ }()
    return
}
```

`out` is the return slot, so the defer is visible.
</details>

### What changed for loop variables in Go 1.22?

<details>
<summary>Answer</summary>

`for i := 0; i < n; i++` and `for i := range s` now create a new `i` per
iteration. Closures and `&i` taken inside the loop no longer all alias the
final value.

That was the most famous Go gotcha, and interviewers still expect you to know
both behaviours. Code that does `i := i` before the capture is still correct
on older compilers; it is just redundant on 1.22+.
</details>

### When does the old loop gotcha still happen?

<details>
<summary>Answer</summary>

When the loop does not declare a new variable: `var i int; for i = 0; i < n;
i++`. There is one `i`, it outlives the loop, and after the loop it holds the
value that made the condition fail (`n` in this form). Closures over that `i`
all see that final value.
</details>

### Do two closures share a variable or a copy?

<details>
<summary>Answer</summary>

They share a variable when they refer to the same one. `cur := n` followed by
a function that returns `cur` closes over the copy, which will not see later
writes to `n`.

Integers are copied. A pointer field, a slice header, or a map header is also
copied - but what it points at is shared.
</details>
