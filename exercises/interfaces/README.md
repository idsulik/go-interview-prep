# interfaces

The interface (type, value) pair, nil versus typed nil, method sets and
receivers, type assertions and type switches.

```console
make test TOPIC=interfaces
```

Theory: [../../docs/theory/interfaces.md](../../docs/theory/interfaces.md)

| # | Task | Level | Type |
|---|---|---|---|
| 01 | `Names` | easy | implement |
| 02 | `IntValue` | medium | implement |
| 03 | `Describe` | medium | implement |
| 04 | `Equal` | hard | implement |
| 05 | `CountingWriter` | medium | implement |
| 06 | `Lookup` | easy | fix |
| 07 | `Accumulator` | medium | fix |
| 08 | nil interfaces | easy | predict |
| 09 | typed nil | hard | predict |

## Hints

Open one only when you are stuck. They are kept here rather than in the task
files so you do not read them by accident.

<details>
<summary>01 Names</summary>

A nil interface is `item == nil`. Range, skip those, append `item.Name()` for
the rest. Size with `make([]string, 0, len(items))` if you like; an empty result
still has to be non-nil.
</details>

<details>
<summary>02 IntValue</summary>

Two type assertions, in either order: `v.(int)` and `v.(*int)`. A successful
`*int` assertion can still hold a nil pointer - check that before you
dereference.
</details>

<details>
<summary>03 Describe</summary>

`switch x := v.(type)`. The `nil` case is the nil interface, not every typed
nil. `[]byte(nil)` has a type, so it is not that case. `%q` and `%T` are in
the header for a reason.
</details>

<details>
<summary>04 Equal</summary>

`a == b` on two `any` values already implements the spec - except it panics when
the dynamic type is incomparable. You are allowed to recover from that and
return false.
</details>

<details>
<summary>05 CountingWriter</summary>

A small struct with an `io.Writer` and an `int`, `Write` on a pointer receiver,
return the pointer and `&s.n`. Value receiver would make the counter look stuck.
</details>

<details>
<summary>06 Lookup</summary>

`return err` when `err` is a nil pointer is not a nil error. What does `err !=
nil` see if the interface has a type?
</details>

<details>
<summary>07 Accumulator</summary>

The interface holds a pointer, but `Add` has a value receiver, so it mutates a
copy. Which receiver would let `Add` see the same `Accumulator` the interface
points at?
</details>

<details>
<summary>08 nil interfaces</summary>

An interface is nil only when both the type and the value are unset. Putting a
nil pointer into `any` sets the type.
</details>

<details>
<summary>09 typed nil</summary>

A nil `*cat` stored in `speaker` is not a nil interface, so `Speak` runs and
`c == nil` inside the method is true. A nil interface has no method table; that
call panics. `case nil` in a type switch matches only the unset interface.
</details>
