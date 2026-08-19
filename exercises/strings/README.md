# strings

Bytes versus runes, UTF-8, string immutability, and building strings without
quadratic concatenation.

```console
make test TOPIC=strings
```

Theory: [../../docs/theory/strings.md](../../docs/theory/strings.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `NthRune` | easy | implement |
| 02 | `TruncateRunes` | medium | implement |
| 03 | `ReverseRunes` | medium | implement |
| 04 | `MapRunes` | hard | implement |
| 05 | `Concat` | medium | implement |
| 06 | `Prefix` | easy | fix |
| 07 | `FindRune` | medium | fix |
| 08 | bytes and runes | easy | predict |
| 09 | copies and invalid UTF-8 | hard | predict |

## Hints

Open one only when you are stuck. They are kept here rather than in the task
files so you do not read them by accident.

<details>
<summary>01 NthRune</summary>

`for i, r := range s` already walks runes and gives you a counter for free - but
`i` is a byte index, so you need a separate rune counter. `utf8.DecodeRuneInString`
is the other honest loop.
</details>

<details>
<summary>02 TruncateRunes</summary>

Walk runes until you have taken `n` of them, then slice `s` at the byte index
where the next rune would have started. `s[:n]` is the bug this task exists to
unlearn.
</details>

<details>
<summary>03 ReverseRunes</summary>

`[]rune(s)` is a copy of the code points. Reverse that slice, then convert back.
Reversing the bytes of a UTF-8 string produces invalid UTF-8.
</details>

<details>
<summary>04 MapRunes</summary>

`range` gives you the runes to feed `f`. Negative means skip, otherwise
`WriteRune` into a `strings.Builder` (or `utf8.AppendRune` into a sized buffer).
`Grow(len(s))` is a safe upper bound: this `f` never expands a rune.
</details>

<details>
<summary>05 Concat</summary>

Sum the lengths, size the buffer once, then write each part. `strings.Join(parts, "")`
is the same idea and is allowed.
</details>

<details>
<summary>06 Prefix</summary>

`len(s)` is bytes. The `n >= len(s)` guard and the `s[:n]` slice are both in
byte space, which is why ASCII looks fine. What should `n` be counting?
</details>

<details>
<summary>07 FindRune</summary>

`s[i]` is a byte. Casting it to `rune` does not decode a character; it just
widens that one byte. How does `range` over a string already give you both the
rune and the byte index you need to return?
</details>

<details>
<summary>08 bytes and runes</summary>

`len` counts bytes. `s[0]` is the first byte, printed as a number. `range`
yields `(byte index, rune)`, and a two-byte character occupies two indexes but
one iteration.
</details>

<details>
<summary>09 copies and invalid UTF-8</summary>

`s[:2]` is two bytes, which is not two runes when a character straddles that
boundary. `[]byte(s)` copies, so mutating the slice cannot change `s`. An
invalid byte is one `range` step whose rune is `utf8.RuneError` (65533).
</details>
