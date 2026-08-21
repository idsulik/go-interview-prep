# closures

Captured variables, defer argument evaluation, named results, and loop
variables.

```console
make test TOPIC=closures
```

Theory: [../../docs/theory/closures.md](../../docs/theory/closures.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `Counter` | easy | implement |
| 02 | `Once` | medium | implement |
| 03 | `Compose` | medium | implement |
| 04 | `Cycle` | hard | implement |
| 05 | `Apply` | medium | implement |
| 06 | `Finish` | easy | fix |
| 07 | `Pair` | medium | fix |
| 08 | defer arguments | easy | predict |
| 09 | loop variables | hard | predict |

## Hints

Open one only when you are stuck. They are kept here rather than in the task
files so you do not read them by accident.

<details>
<summary>01 Counter</summary>

A local `n` and a returned `func() int` that increments it. Each call to
`Counter()` gets its own `n`.
</details>

<details>
<summary>02 Once</summary>

Close over a `done` flag and the saved result. Run `f` only when `done` is
still false. A nil `f` just leaves the result at 0.
</details>

<details>
<summary>03 Compose</summary>

Return a function that calls `g` then `f`, skipping whichever is nil. That
returned function is the composition.
</details>

<details>
<summary>04 Cycle</summary>

Close over an index into `vals`. After you yield `vals[i]`, advance
`i % len(vals)`. The empty case is a function that always returns 0 - no
modulo of zero.
</details>

<details>
<summary>05 Apply</summary>

A loop over `steps`. Skip nils, feed the previous result into the next
function. No steps means return `x`.
</details>

<details>
<summary>06 Finish</summary>

`return n` copies the value, then the deferred increment mutates a parameter
the caller will never see. A named result can still be changed after that
assignment; or just return `n+1`.
</details>

<details>
<summary>07 Pair</summary>

`cur := n` copies the integer. `get` then closes over that copy, which stays
0. Both functions need to refer to the same `n`.
</details>

<details>
<summary>08 defer arguments</summary>

Defers run last-in first-out. Arguments to `defer fmt.Println(...)` are
evaluated when the defer is registered. A deferred function body runs later
and sees the current `n`.
</details>

<details>
<summary>09 loop variables</summary>

Since Go 1.22, `for i := ...` makes a new `i` each iteration. `for i = ...`
assigns to one variable that outlives the loop, and that is what the closures
see - including the final increment that makes the condition fail.
</details>
