# stdlib

`sort`, `encoding/json`, `io.Reader`/`Writer`, and `time`.

```console
make test TOPIC=stdlib
```

Theory: [../../docs/theory/stdlib.md](../../docs/theory/stdlib.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `SortPeople` | easy | implement |
| 02 | `MarshalUser` | medium | implement |
| 03 | `Drain` | medium | implement |
| 04 | `LimitWriter` | hard | implement |
| 05 | `FormatUTC` | medium | implement |
| 06 | `AgeFromJSON` | easy | fix |
| 07 | `DecodePoint` | medium | fix |
| 08 | JSON | easy | predict |
| 09 | time | hard | predict |

## Hints

Open one only when you are stuck. They are kept here rather than in the task
files so you do not read them by accident.

<details>
<summary>01 SortPeople</summary>

`sort.Slice` takes the slice and a less function. Compare Age first; if they
are equal, compare Name. `sort.Slice` on a nil slice is a no-op.
</details>

<details>
<summary>02 MarshalUser</summary>

`json` tags set the key names. `omitempty` skips empty strings. Do not put it on
`admin`: false is the empty bool, and the contract wants that key present.
</details>

<details>
<summary>03 Drain</summary>

`io.ReadAll` already implements this. If you write the loop yourself, treat
`io.EOF` as success and keep any bytes that arrived with the error.
</details>

<details>
<summary>04 LimitWriter</summary>

A pointer struct that holds the remaining budget. Slice the input to what is
left, write that, then return an error when the caller asked for more than the
budget (or the budget is already 0).
</details>

<details>
<summary>05 FormatUTC</summary>

Convert to UTC, then `Format` with the reference layout `2006-01-02T15:04:05Z`.
Layouts are that exact date, not `YYYY-MM-DD`.
</details>

<details>
<summary>06 AgeFromJSON</summary>

JSON numbers unmarshaled into `any` are not `int`. Which numeric type does
`encoding/json` actually use?
</details>

<details>
<summary>07 DecodePoint</summary>

The lookup keys have to match the JSON object keys exactly. Map index is not
the same as unmarshaling into a struct.
</details>

<details>
<summary>08 JSON</summary>

`omitempty` on a slice treats both nil and empty as empty. Without it, nil and
empty are different JSON values.
</details>

<details>
<summary>09 time</summary>

`Equal` compares the instant. `==` also compares the location. `In` keeps the
instant and changes how wall-clock fields are read.
</details>
