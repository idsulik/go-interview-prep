# Theory: structs

Try to answer before you unfold, then go do the tasks in
[exercises/structs](../../exercises/structs) - the ones marked `predict` check
the same knowledge with real code.

### What does assignment copy?

<details>
<summary>Answer</summary>

The whole struct, field by field. `b := a` then `b.X = 9` leaves `a.X` alone.

A pointer field is copied as a pointer: both structs then see the same
pointee. A slice or map field is copied as a header: same backing store. That
is why a "copy" of a struct with a slice still aliases.
</details>

### What is the zero value of a struct?

<details>
<summary>Answer</summary>

Every field at its own zero: `""`, `0`, `nil`, `false`. `var p Point` is
usable. APIs that treat zero as "unset" cannot tell "age 0" from "age not
provided" - use a pointer, or a separate flag, if that distinction matters.
</details>

### When is a struct comparable?

<details>
<summary>Answer</summary>

When every field is. Then it can be a map key and you can use `==`. A slice,
map, or function field makes the struct incomparable: `==` does not compile,
and putting it in a map is a compile error.

`==` on two `any` values that hold such a struct panics at run time. Compare
field by field, or use `reflect.DeepEqual` when you mean deep equality.
</details>

### What does embedding promote?

<details>
<summary>Answer</summary>

The inner type's fields and methods appear on the outer type: `e.City` is
`e.Address.City` when `Address` is embedded. Name collisions are a compile
error if you refer to the name without picking a side (`e.A.N` vs `e.B.N`).

Promotion is not inheritance. There is no subclass, and an outer value is not
an inner value. A method with an outer receiver does not satisfy an interface
the inner type satisfies unless the outer type has that method too.
</details>

### What is a struct tag?

<details>
<summary>Answer</summary>

A string literal on a field: `` Name string `json:"name" db:"full_name"` ``.
`reflect.StructTag.Get("json")` returns `name`. `encoding/json` and friends
read these; the language does not interpret them.

Only exported fields (uppercase) are visible to `json.Marshal` and to
`reflect` `Set` from another package. A correct tag on an unexported field
still encodes as `{}`.
</details>

### Why does a value receiver not persist mutations?

<details>
<summary>Answer</summary>

The receiver is a copy, like any other argument. `func (p Point) Move(...)`
writes `p.X` on that copy. Use `func (p *Point) Move(...)` when the method
must change the caller.

A pointer receiver on an addressable value is auto-addressed: `p.Move()` works
for `p Point`. A value receiver on a pointer auto-dereferences. Embedding
promotes both, with the same addressability rules.
</details>

### Size and padding?

<details>
<summary>Answer</summary>

The compiler inserts padding so each field sits on its alignment. Field order
changes size: `byte, int64, byte` is larger than `byte, byte, int64` on 64-bit.
`unsafe.Sizeof` reports the result; do not hard-code it across architectures.

This rarely matters until you have a lot of values or are talking to C. Prefer
readable layout unless you have measured.
</details>
