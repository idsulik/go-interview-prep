# Theory: slices

Questions interviewers actually ask, with the answers folded away. Try to answer
before you unfold, and then go do the tasks in
[exercises/slices](../../exercises/slices) - the ones marked `predict` check the
same knowledge with real code.

### What exactly is a slice?

<details>
<summary>Answer</summary>

A three-word struct: a pointer to an array element, a length, and a capacity. It
is a *value*, so assigning a slice or passing it to a function copies those three
words - and both copies point at the same array.

That single fact explains almost every slice question: why a function can change
your elements but not your length, why two slices can alias, and why `append`
sometimes affects the original and sometimes does not.
</details>

### Why does a function that appends to a slice not change the caller's slice?

<details>
<summary>Answer</summary>

`append` may return a slice with a different length, and possibly a different
array. The callee's header is a copy, so updating it changes nothing for the
caller. If the append fitted into the existing capacity, the *elements* the caller
can see may well have changed - which is the confusing part.

Either return the new slice, or take a `*[]int`.
</details>

### What is the difference between `len` and `cap`?

<details>
<summary>Answer</summary>

`len` is how many elements you may index. `cap` is how many elements exist between
the slice's first element and the end of the backing array, so it is the room
`append` can use before it has to allocate.

For `s[low:high]`, the new `len` is `high-low` and the new `cap` runs from `low` to
the end of the original array - not to `high`. That surprises people.
</details>

### What does `s[low:high:max]` do?

<details>
<summary>Answer</summary>

A full slice expression. It sets `len` to `high-low` and `cap` to `max-low`, so you
can hand out a subslice that cannot grow into memory it does not own. `s[a:b:b]`
gives a slice whose `cap` equals its `len`, so the very first `append` reallocates.

This is how you safely return a view into internal storage.
</details>

### How does `append` grow a slice?

<details>
<summary>Answer</summary>

If the new length fits in `cap`, it writes in place and returns a header with a
bigger `len` - no allocation, and the change is visible through every other slice
over that array. Otherwise it allocates a bigger array, copies, and returns a
header pointing at the new one, which is now disconnected from the old.

The growth factor is an implementation detail. It used to be "double below 1024,
then 1.25x"; modern Go uses a smoother curve and rounds to size classes. Do not
build anything on the exact numbers - and be suspicious of any interview answer
that insists on one.
</details>

### `copy(dst, src)` - how many elements move?

<details>
<summary>Answer</summary>

`min(len(dst), len(src))`, and it returns that number. Capacity is irrelevant: a
`dst` with plenty of capacity but zero length copies nothing, which is a classic
bug. Overlapping slices are handled correctly, so `copy(s[i:], s[i+1:])` is the
normal way to delete an element.
</details>

### How do you delete an element from a slice?

<details>
<summary>Answer</summary>

Order preserved: `copy(s[i:], s[i+1:]); s = s[:len(s)-1]`, which is O(n).

Order not important: `s[i] = s[len(s)-1]; s = s[:len(s)-1]`, which is O(1).

Follow-up worth knowing: if the elements are pointers, the value that used to sit
at the end is still in the array beyond `len`, so it stays reachable and cannot be
collected. Zero the tail element if that matters.
</details>

### Is a nil slice the same as an empty slice?

<details>
<summary>Answer</summary>

Almost. `len`, `cap`, `range` and `append` behave identically, and a nil slice is
the idiomatic empty value. They differ in that `s == nil` is true for only one of
them, and `encoding/json` marshals a nil slice as `null` and an empty one as `[]`.

Prefer nil for "no elements" unless an API contract says otherwise.
</details>

### Why is `for i, v := range s` sometimes a performance problem?

<details>
<summary>Answer</summary>

`v` is a copy of the element. For a slice of large structs that copy costs real
time, so index with `s[i]` or range over indexes only. It also means writing to
`v` does nothing to the slice.

The range expression is evaluated once, so appending inside the loop does not make
the loop run longer.
</details>

### How do you pre-size a slice, and why bother?

<details>
<summary>Answer</summary>

`make([]T, 0, n)` when you know roughly how many elements you will append. It
turns a sequence of grow-and-copy allocations into one, which shows up clearly in
`-benchmem`.

`make([]T, n)` gives you `n` zero values you can index - reaching for that and then
appending as well is a common mistake, and it produces a slice twice as long as
you wanted.
</details>

### Two slices - how do you tell whether they share an array?

<details>
<summary>Answer</summary>

Compare element addresses: `&a[0] == &b[0]` for the start, or use
`unsafe.SliceData`. Slices themselves are not comparable with `==` (only against
nil), because comparing three-word headers rarely means what people expect.
</details>
