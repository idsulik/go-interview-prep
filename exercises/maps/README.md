# maps

The nil map, the comma-ok idiom, randomised iteration order, maps as sets, and
producing deterministic output from an unordered container.

```console
make test TOPIC=maps
```

Theory: [../../docs/theory/maps.md](../../docs/theory/maps.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `WordCount` | easy | implement |
| 02 | `SortedKeys` | easy | implement |
| 03 | `Intersect` | medium | implement |
| 04 | `GroupByLength` | medium | implement |
| 05 | `TopK` | hard | implement |
| 06 | `Index` | easy | fix |
| 07 | `Score` | medium | fix |
| 08 | nil map behaviour | medium | predict |
| 09 | iteration order | hard | predict |

## Hints

<details>
<summary>01 WordCount</summary>

`strings.Fields` splits on any run of whitespace and drops empty fields, which is
exactly the definition the task uses. Then remember that `m[k]++` works on a key
that is not there yet.
</details>

<details>
<summary>02 SortedKeys</summary>

`len` and `range` are both legal on a nil map, so there is no special case to
write. Size the slice with `make([]string, 0, len(m))` and sort at the end.
</details>

<details>
<summary>03 Intersect</summary>

Pick the smaller map to iterate over and probe the larger one. `struct{}{}` is
the value you store.
</details>

<details>
<summary>04 GroupByLength</summary>

`utf8.RuneCountInString`. Appending to `out[n]` works even when the key is
missing, because the zero value of a slice is nil and appending to nil is fine.
</details>

<details>
<summary>05 TopK</summary>

Collect the keys, then `sort.Slice` with a comparison that falls back to the key
when the counts are equal. Clamp `k` to the number of keys before slicing.
</details>

<details>
<summary>06 Index</summary>

`var m map[string]int` and `make(map[string]int)` are not the same thing. One of
them can be read from but not written to.
</details>

<details>
<summary>07 Score</summary>

The index expression has a two-value form. Use it, and stop inferring presence
from the value.
</details>

<details>
<summary>08 nil map behaviour</summary>

Reading, `len`, `delete` and `range` are all fine on a nil map. Writing is not.
The panic message is a runtime error with a very specific wording, and it is part
of the answer.
</details>

<details>
<summary>09 iteration order</summary>

The order of the pair lines is not defined - that is why the test compares as a
multiset. The last line is what deterministic output from a map looks like.
</details>
