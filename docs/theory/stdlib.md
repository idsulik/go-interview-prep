# Theory: stdlib

Try to answer before you unfold, then go do the tasks in
[exercises/stdlib](../../exercises/stdlib) - the ones marked `predict` check
the same knowledge with real code.

### How do you sort a slice of structs?

<details>
<summary>Answer</summary>

`sort.Slice(s, func(i, j int) bool { return s[i].Key < s[j].Key })`, or
`slices.SortFunc` in Go 1.21+. The less function must be a strict weak order:
if you need a tie-break, put it in less, do not rely on the original order
unless you use `sort.SliceStable`.

`sort.Ints` / `sort.Strings` exist for the primitive cases. Implementing
`sort.Interface` (`Len`, `Less`, `Swap`) is the older form and still shows up
in interviews.
</details>

### Why do JSON keys not match my struct fields?

<details>
<summary>Answer</summary>

Tags set the key used when marshaling. Unmarshal into a struct prefers an
exact match and then a case-insensitive one, so `"x"` fills `X` with or
without a tag. A tag `json:"x"` is still the contract with the wire format.

Into a `map[string]T`, keys are exact: `m["X"]` is not `m["x"]`.

`omitempty` drops the field when the value is the type's empty value: `0`,
`""`, `false`, `nil`, and a slice or map of length 0. That last point is why a
nil slice and an empty slice both vanish with `omitempty`, but without it they
are `null` vs `[]`.
</details>

### What type is a JSON number in `map[string]any`?

<details>
<summary>Answer</summary>

`float64`. Always. `payload["age"].(int)` fails even for `{"age":7}`. Decode
into a struct with an `int` field, or assert `float64` and convert.

`Decoder.UseNumber` stores `json.Number` (a string) instead, which is the
escape hatch when you need exact integers larger than 53 bits.
</details>

### What does `io.Reader.Read` return at the end?

<details>
<summary>Answer</summary>

`n, io.EOF`: some last bytes and the end signal. You must keep the `n` bytes.
Returning `io.EOF` to *your* caller is usually wrong; `io.ReadAll` and
`io.Copy` treat EOF as success.

A `Read` of 0 bytes and a nil error is legal but means "try again". Never spin
on that without a backoff or a switch to a different API.
</details>

### How do you cap how much is written or read?

<details>
<summary>Answer</summary>

`io.LimitReader(r, n)` on the read side. There is no `LimitWriter` in io; you
write a small wrapper that tracks a remaining budget and returns a short write
plus an error when the budget is gone. `io.MultiWriter`, `io.TeeReader`, and
`io.Copy` are the other wrappers interviewers expect you to name.
</details>

### Why is `t1 == t2` false for the same instant?

<details>
<summary>Answer</summary>

`time.Time` holds a wall time, a monotonic reading, and a `*Location`. `==`
compares all of that. `Equal` compares the instant only.

`Format` and `Hour` use the location. `In(loc)` keeps the instant and changes
the location, so the clock hands move. Convert to UTC before you format if the
output must not depend on where the value came from.
</details>

### What is the time layout string?

<details>
<summary>Answer</summary>

The reference time `Mon Jan 2 15:04:05 MST 2006` (1 2 3 4 5 6 7 in American
order). You write that date in the shape you want: `"2006-01-02"`,
`"15:04:05"`, `"2006-01-02T15:04:05Z07:00"`.

`YYYY-MM-DD` is not a Go layout. `time.RFC3339` is the named constant for
timestamps with a zone offset.
</details>

### When do you write a table test?

<details>
<summary>Answer</summary>

Whenever more than one input matters. A slice of structs with `name`, inputs,
and `want`, then `t.Run(tc.name, ...)`. That is the stdlib style: one
assertion shape, many cases, a name in the failure.

Interviewers look for it because it is how the standard library tests itself.
</details>
