# Theory: strings

Try to answer before you unfold, then go do the tasks in
[exercises/strings](../../exercises/strings) - the ones marked `predict` check
the same knowledge with real code.

### What exactly is a string?

<details>
<summary>Answer</summary>

A read-only slice of bytes, with a two-word header: a pointer and a length. It
is a *value*, so assigning a string copies those two words, and both copies may
point at the same underlying bytes.

The bytes are almost always UTF-8, but the type does not enforce that. A string
can hold arbitrary binary data, including invalid UTF-8. `string` and `[]byte`
differ in mutability, not in the alphabet they store.
</details>

### What is a rune, and how is it different from a byte?

<details>
<summary>Answer</summary>

A `byte` is `uint8`. A `rune` is `int32` and holds a Unicode code point.

UTF-8 encodes a code point in one to four bytes, so the i-th byte is rarely the
i-th character. ASCII is the coincidence that makes the two look the same: every
ASCII rune is a single byte below 128.
</details>

### Why is `len(s)` not the number of characters?

<details>
<summary>Answer</summary>

`len(s)` is the number of bytes. `"го"` has `len` 4 and two runes. `"🙂"` has
`len` 4 and one rune.

`utf8.RuneCountInString(s)` counts code points, which is what people usually
mean by "characters". Even that is not grapheme clusters: a letter plus a
combining mark is two runes and one user-perceived character.
</details>

### What does `for i, r := range s` actually iterate?

<details>
<summary>Answer</summary>

Runes, not bytes. `r` is the code point and `i` is its starting *byte* index, so
the indexes go 0, 2, 4, … on a string of two-byte characters, not 0, 1, 2.

A `for i := 0; i < len(s); i++` loop is a byte loop. Mixing the two is how you
skip continuation bytes, or decode them as characters they are not.
</details>

### Why does `s[i]` not give you the i-th character?

<details>
<summary>Answer</summary>

`s[i]` is the i-th byte, type `byte`. There is no `s[i]` for runes. To get the
n-th character you decode from the start (a `range`, or `utf8.DecodeRuneInString`
in a loop), or you pay for `[]rune(s)[n]`.

`rune(s[i])` does not decode anything. It zero-extends that one byte to `int32`.
</details>

### Why can't you mutate a string? What does `[]byte(s)` do?

<details>
<summary>Answer</summary>

Strings are immutable: there is no `s[i] = ...`. That lets the runtime share
backing bytes between strings, including between a string and a substring
`s[i:j]`.

`[]byte(s)` and `string(b)` copy. Mutating the slice cannot change the string,
and the conversion is an allocation. The copy is the point - without it, a
conversion would let you mutate a value the language calls immutable.

(There is an `unsafe` escape hatch. Do not use it unless you can state the
lifetime rules; interviewers treat it as a smell.)
</details>

### How do you concatenate many strings without going quadratic?

<details>
<summary>Answer</summary>

`+=` in a loop copies the whole result on every iteration, so n pieces cost
O(n²). Size the output once: `strings.Builder` with `Grow`, `strings.Join`, or
`make([]byte, 0, n)` plus `append`.

`Builder` is the default answer. `Join` is the right one when you already have
the pieces in a slice. Both are linear.
</details>

### What does ranging over invalid UTF-8 produce?

<details>
<summary>Answer</summary>

Each bad byte becomes `utf8.RuneError` (`U+FFFD`, 65533) and advances `i` by
one. The loop does not panic, and `len` still reports the original byte count.

Writing that rune back out encodes the replacement character as three bytes
(`ef bf bd`), not the original invalid byte. `utf8.ValidString` is how you ask
whether the input was well-formed at all.
</details>

### Do string slices copy the bytes?

<details>
<summary>Answer</summary>

No. `s[i:j]` is a new header over the same array, the same idea as a slice
expression. Because the bytes are immutable that sharing is safe - unlike
`[]byte`, where a subslice can be written through.

The catch is the indexes: `i` and `j` are in bytes. `s[:2]` on `"héllo"` cuts
through `é` and the result is not valid UTF-8.
</details>

### `string` or `[]byte` - when do you pick which?

<details>
<summary>Answer</summary>

`string` when the value is text you will not mutate: keys, names, messages.
`[]byte` when you are decoding, buffering, or writing, because you can append
and the `io` interfaces talk in bytes.

Converting back and forth in a hot loop is a real cost. Keep one representation
and convert at the boundary. `bytes` and `strings` in the standard library are
deliberately parallel so that choice does not change the algorithm.
</details>
