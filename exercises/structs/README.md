# structs

Value semantics, comparability, embedding, tags, and what a copy actually
shares.

```console
make test TOPIC=structs
```

Theory: [../../docs/theory/structs.md](../../docs/theory/structs.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `Overlay` | easy | implement |
| 02 | `Clone` | medium | implement |
| 03 | `Tag` | medium | implement |
| 04 | `Set` | hard | implement |
| 05 | `Index` | medium | implement |
| 06 | `Move` | easy | fix |
| 07 | `MarshalUser` | medium | fix |
| 08 | copy | easy | predict |
| 09 | embed and pointer | hard | predict |

## Hints

Open one only when you are stuck. They are kept here rather than in the task
files so you do not read them by accident.

<details>
<summary>01 Overlay</summary>

A zero string is `""`, a zero int is `0`. Copy a field from `over` only when it
is not that. Returning `base` after those assignments is enough: the parameter
is already a copy.
</details>

<details>
<summary>02 Clone</summary>

Assignment copies the slice header, not the backing array. `copy` into a new
slice. A nil `Tags` should stay nil, not become empty.
</details>

<details>
<summary>03 Tag</summary>

`reflect.TypeOf`, walk a pointer with `Elem`, then `FieldByName` and
`Tag.Get`. `TypeOf` on a nil pointer still has a type, so the tags are there.
`TypeOf(nil)` does not.
</details>

<details>
<summary>04 Set</summary>

`reflect.ValueOf(dst).Elem()` is the struct, and `FieldByName` is settable only
on an exported field of an addressable value. Check `Kind`, `CanSet`, and that
the value's type is assignable before `Set`. A non-pointer has no `Elem` you
can write.
</details>

<details>
<summary>05 Index</summary>

A struct is a legal map key when every field is comparable. `Item` is, so
`map[Item]int` and `out[it]++` is the whole function. Size with
`make(map[Item]int, len(items))` if you like; an empty result still has to be
non-nil.
</details>

<details>
<summary>06 Move</summary>

The receiver is a copy. Which receiver would let `Move` write the same `Point`
the caller still holds?
</details>

<details>
<summary>07 MarshalUser</summary>

`encoding/json` only sees exported fields. The tag is already right. What is
the difference between `name` and `Name`?
</details>

<details>
<summary>08 copy</summary>

`b := a` copies the pair. After that, `a` and `b` are two values.
</details>

<details>
<summary>09 embed and pointer</summary>

`b := a` copies the outer struct: the embedded `inner` is a new value, the
pointer field still holds the same address. `b.N` is the promoted field on
that copy. `b.P.N` is not.
</details>
