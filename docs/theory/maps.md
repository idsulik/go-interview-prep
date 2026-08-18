# Theory: maps

Try to answer before you unfold, then go do the tasks in
[exercises/maps](../../exercises/maps).

### What can you do with a nil map, and what panics?

<details>
<summary>Answer</summary>

Legal: read (you get the zero value), `len` (0), `delete` (no-op), `range` (zero
iterations), and comparing against nil. Only writing panics, with
`assignment to entry in nil map`.

That asymmetry is why the bug survives review: the broken code looks fine until
something actually stores a value.
</details>

### How do you tell a missing key from a key holding the zero value?

<details>
<summary>Answer</summary>

The two-value form of the index expression: `v, ok := m[k]`. There is no other
way - the one-value form cannot distinguish them, because a missing key yields
exactly the zero value.

This is why `map[string]bool` is a poor set when `false` is meaningful, and why
`map[string]struct{}` is the idiomatic one.
</details>

### Is map iteration order random, or just unspecified?

<details>
<summary>Answer</summary>

Actively randomised. The runtime starts each `range` at a random bucket and a
random offset within it, so even two loops over the same unmodified map give
different orders. It is deliberate: it stops people depending on an order that the
implementation is free to change.

To produce deterministic output, collect the keys, sort them, and iterate the
sorted slice.
</details>

### Is it safe to delete entries while ranging over a map?

<details>
<summary>Answer</summary>

Yes. Deleting during a range is explicitly allowed: an entry deleted before the
loop reaches it will not be produced.

Adding during a range is legal but unpredictable: a new entry may or may not be
visited. If you need to add, collect first and add afterwards.
</details>

### Are maps safe for concurrent use?

<details>
<summary>Answer</summary>

No. Concurrent reads alone are fine, but a read concurrent with a write is a data
race, and the runtime has a dedicated detector for it that throws
`fatal error: concurrent map writes` - unrecoverable, not a normal panic.

Guard with a `sync.RWMutex`, or use `sync.Map` when the access pattern is
write-once, read-many with disjoint keys. Plain map plus mutex is the right default;
`sync.Map` has a narrow niche and a worse API.
</details>

### Why can't you take the address of a map element?

<details>
<summary>Answer</summary>

`&m[k]` does not compile. Growing a map moves entries between buckets, so any
pointer to an element could be invalidated at any insertion.

The practical consequence: with `map[string]SomeStruct` you cannot write
`m[k].Field = v`. Either store a pointer (`map[string]*SomeStruct`), or read the
struct out, modify the copy, and write it back.
</details>

### What types can be map keys?

<details>
<summary>Answer</summary>

Any comparable type: booleans, numbers, strings, pointers, channels, interfaces,
and structs or arrays whose fields are all comparable. Slices, maps and functions
cannot be keys.

Two gotchas: a struct key compares field by field, so it works well; and an
interface key panics at runtime if the dynamic value turns out to be
non-comparable. Also `NaN` as a float key is pathological - it never equals
itself, so you can never read the entry back.
</details>

### How do you pre-size a map, and does it matter?

<details>
<summary>Answer</summary>

`make(map[K]V, n)` sizes the table for about `n` entries and avoids repeated
rehashing as it grows. It is a real win for large known-size maps and irrelevant
for small ones. Note that `n` is a hint, not a capacity: there is no `cap` for maps.
</details>

### Does deleting entries shrink a map's memory?

<details>
<summary>Answer</summary>

No. A map never gives buckets back. A map that once held ten million entries and
now holds ten still owns the big table, so a long-lived map used as a cache is a
slow memory leak.

Fix: rebuild it periodically into a fresh map and drop the old one.
</details>

### `map[string]struct{}` or `map[string]bool` for a set?

<details>
<summary>Answer</summary>

`struct{}` occupies zero bytes, so the set costs only keys and table overhead, and
membership is unambiguous - the only way an entry exists is if you put it there.

`map[string]bool` reads slightly more nicely (`if set[k]`) and is fine when you
never store `false`. Interviewers just want to hear that you know `struct{}` is
zero-sized and why that matters.
</details>
