# slices

The slice header, the shared backing array, `append` and its reallocation rules,
`copy`, and in-place algorithms.

```console
make test TOPIC=slices
```

Theory: [../../docs/theory/slices.md](../../docs/theory/slices.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `RemoveAt` | easy | implement |
| 02 | `Chunk` | medium | implement |
| 03 | `DedupInPlace` | medium | implement |
| 04 | `Rotate` | hard | implement |
| 05 | `Merge` | medium | implement |
| 06 | `Clone` | easy | fix |
| 07 | `SplitHalf` | medium | fix |
| 08 | append and shared capacity | easy | predict |
| 09 | subslice aliasing | hard | predict |

## Hints

Open one only when you are stuck. They are kept here rather than in the task
files so you do not read them by accident.

<details>
<summary>01 RemoveAt</summary>

`copy` accepts overlapping slices and handles the direction for you, so shifting
the tail left is a single call. Return a slice one shorter than the original -
the backing array does not change.
</details>

<details>
<summary>02 Chunk</summary>

`s[low:high]` gives the chunk everything from `low` to the end of the array as
capacity. `s[low:high:high]` does not. That third index is the whole exercise.
</details>

<details>
<summary>03 DedupInPlace</summary>

Two indexes: one reads forward, one marks where the next kept value goes. Compare
each value against the last one you kept, not against its neighbour in the
original.
</details>

<details>
<summary>04 Rotate</summary>

Reverse the whole slice, then reverse the first `n-k` elements, then the last `k`.
Normalise `k` first with `((k % n) + n) % n` so that negative values and values
larger than the length both fall out for free.
</details>

<details>
<summary>05 Merge</summary>

`make([]int, 0, len(a)+len(b))` allocates once and never grows. Walk both inputs
with an index each, then append whatever is left of the one you did not exhaust -
`append(out, a[i:]...)` does that in one line.
</details>

<details>
<summary>06 Clone</summary>

Ask yourself what `s[:]` actually produces. A slice expression builds a new
header; nothing is copied. What is the only way to get new storage?
</details>

<details>
<summary>07 SplitHalf</summary>

Same tool as task 02. The first half must not be allowed to grow into the second
half's memory.
</details>

<details>
<summary>08 append and shared capacity</summary>

Both appends see the same length and the same spare capacity, so both write to
the same index. Nothing reallocates, so `t` and `u` are views over one array.
</details>

<details>
<summary>09 subslice aliasing</summary>

`cap` of `a[1:3]` runs from index 1 to the end of the array, not to index 3. An
append that fits in the capacity writes through to `a`; one that does not, copies
away and stops being connected to it. The last part switches to a full slice
expression, which caps the subslice at its own length.
</details>
