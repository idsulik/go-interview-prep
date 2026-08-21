# generics

Type parameters, constraints, and generic types.

```console
make test TOPIC=generics
```

Theory: [../../docs/theory/generics.md](../../docs/theory/generics.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `First` | easy | implement |
| 02 | `Filter` | medium | implement |
| 03 | `Convert` | medium | implement |
| 04 | `Set` | hard | implement |
| 05 | `Clamp` | medium | implement |
| 06 | `Last` | easy | fix |
| 07 | `Reverse` | medium | fix |
| 08 | inference | easy | predict |
| 09 | type sets | hard | predict |

## Hints

Open one only when you are stuck. They are kept here rather than in the task
files so you do not read them by accident.

<details>
<summary>01 First</summary>

`var zero T` is the zero value for whatever T is instantiated with. Return
`s[0], true` when the slice is not empty.
</details>

<details>
<summary>02 Filter</summary>

Allocate a new slice, range `s`, append when `keep` is non-nil and returns
true. Size with `make([]T, 0, len(s))` if you like; an empty result still has
to be non-nil.
</details>

<details>
<summary>03 Convert</summary>

Two type parameters: T is the input element, U is what `f` returns.
`make([]U, 0, len(s))` then append `f(v)`. Do not `make([]U, len(s))` and then
append - that doubles the length.
</details>

<details>
<summary>04 Set</summary>

A `map[T]struct{}` inside the struct. `comparable` is required because map keys
are. Initialise the map in `NewSet` so a later `Add` does not panic.
</details>

<details>
<summary>05 Clamp</summary>

Ordinary comparisons: `v < lo` and `v > hi`. The `~` on the constraint is why
a defined `int` type is allowed. Do not special-case `int`.
</details>

<details>
<summary>06 Last</summary>

Empty is already right. The non-empty return uses index 0. Which index is the
last element?
</details>

<details>
<summary>07 Reverse</summary>

The loop swaps in place, so the result is `s` itself. Copy first, reverse the
copy. `Reverse(nil)` should stay nil.
</details>

<details>
<summary>08 inference</summary>

`shown(3)` infers T as `int`. `shown(x)` infers T as `any` because that is the
type of `x`, not the 3 inside it. `shown[any](3)` names T explicitly. `%T` of
`[]T(nil)` prints the slice type.
</details>

<details>
<summary>09 type sets</summary>

`~int` means int or any defined type whose underlying type is int. Untyped
constants 2 and 3 infer `int` unless you instantiate with `[Age]`. `%T` of an
`Age` value includes the package name.
</details>
