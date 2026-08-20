# Theory: interfaces

Try to answer before you unfold, then go do the tasks in
[exercises/interfaces](../../exercises/interfaces) - the ones marked `predict`
check the same knowledge with real code.

### What is an interface value?

<details>
<summary>Answer</summary>

A two-word pair: a *type* (a pointer to a method table / type info) and a
*value* (usually a pointer to the concrete data). Assigning an interface copies
those two words.

`var i I` leaves both words unset. That is the only nil interface. Putting a
value in sets both, even if the value itself is a nil pointer.
</details>

### Why is a nil pointer stored in an interface not `== nil`?

<details>
<summary>Answer</summary>

Because the type word is set. `var p *T; var i I = p` has type `*T` and value
`nil`. `p == nil` is true; `i == nil` is false.

This is the classic `error` bug: `var err *MyError; return err` returns a non-nil
interface. Return the untyped `nil` instead, or do not declare the concrete
pointer at all.
</details>

### How does a type satisfy an interface?

<details>
<summary>Answer</summary>

Implicitly, by having the methods. There is no `implements` keyword. The
compiler checks at the assignment: `var w io.Writer = &bytes.Buffer{}`.

`var _ io.Writer = (*bytes.Buffer)(nil)` is a useful compile-time assertion that
does not run any code. If you later remove `Write`, the line stops compiling.
</details>

### What is the method set of `T` versus `*T`?

<details>
<summary>Answer</summary>

`T` has the methods declared with a value receiver. `*T` has those *plus* the
methods declared with a pointer receiver.

So `*T` satisfies every interface `T` does, and possibly more. `T` does not
satisfy an interface that requires a pointer method - there would be nothing
to take the address of if the value is not addressable (a map element, a
function return).
</details>

### Value receiver or pointer receiver?

<details>
<summary>Answer</summary>

Pointer if the method mutates, or if the struct is large, or if some methods
already use a pointer (keep the set consistent). Value if the type is small and
immutable in practice: `time.Time`, small structs you want copied.

Once a value sits in an interface, a value-receiver method always sees a copy.
That is why `Add` with a value receiver cannot accumulate through `Adder`.
</details>

### Type assertion: when do you use the comma-ok form?

<details>
<summary>Answer</summary>

Always, unless a panic is the behaviour you want. `v.(T)` panics if the dynamic
type is not `T`. `v, ok := v.(T)` returns the zero `T` and `false` instead.

A successful assertion to `*T` can still give you a nil pointer. Comma-ok
answers "was it this type?", not "is there a value?".
</details>

### What does a type switch actually switch on?

<details>
<summary>Answer</summary>

The dynamic type. `case nil` is the nil *interface*, not every typed nil.
`case *int` matches a `*int`, including `(*int)(nil)`. `case error` matches any
type whose method set includes `Error() string`.

There is no fallthrough. Use `case int, int64:` to group.
</details>

### Are interface values comparable?

<details>
<summary>Answer</summary>

Yes, with `==`, when the dynamic types are comparable: same type and equal
values, or both nil. Different types are not equal.

If the dynamic types match and are incomparable (slices, maps, functions), `==`
panics at runtime. That is why `any` as a map key is legal at compile time and
dangerous at run time.
</details>

### Empty interface - `any` or `interface{}`?

<details>
<summary>Answer</summary>

The same type. `any` is an alias since Go 1.18. It has no methods, so every type
satisfies it, which is why it is a box, not an abstraction.

Use a real interface when callers should share behaviour (`io.Reader`). Use
`any` when you are writing a type switch or a container that must hold mixed
values. `any` is not a substitute for generics.
</details>

### Can you take the address of an interface's dynamic value?

<details>
<summary>Answer</summary>

Not through the interface. There is no `&i` that yields `*T`. Type-assert to
the concrete pointer (`i.(*T)`) if you stored a pointer, or assert to `T` and
copy.

This is why APIs that need to mutate return pointers, and why wrapping
`bytes.Buffer` by value in `io.Writer` does not compile: `Write` has a pointer
receiver.
</details>
