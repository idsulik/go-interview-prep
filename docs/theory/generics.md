# Theory: generics

Try to answer before you unfold, then go do the tasks in
[exercises/generics](../../exercises/generics) - the ones marked `predict`
check the same knowledge with real code.

### What is a type parameter?

<details>
<summary>Answer</summary>

A placeholder type on a function or type, written in brackets: `func First[T
any](s []T) (T, bool)`. At each call the compiler instantiates a concrete
version. `any` is the constraint "every type".

The zero value of T is `var zero T` (or `*new(T)` for a pointer to one). There
is no `nil` for a non-pointer T.
</details>

### How does type inference work?

<details>
<summary>Answer</summary>

The compiler infers T from the arguments. `First([]int{1})` is `First[int]`.
You write the type arguments when inference cannot see them:
`NewSet[int]()`, or when you want a different type than the argument's:
`shown[any](3)`.

Inference uses the type of the argument, not the value inside an interface.
`var x any = 3; shown(x)` infers `any`, not `int`.
</details>

### `any` or `comparable`?

<details>
<summary>Answer</summary>

`any` allows every type. `==` and map keys need `comparable`. A constraint is
an interface: `comparable`, a method set, or a type set.

If you put `T any` and then write `x == v`, it will not compile. That is the
usual interview follow-up after `Index` or `Set`.
</details>

### What does `~int` mean?

<details>
<summary>Answer</summary>

The type set of underlying type `int`. Plain `int` in a union is only `int`
itself. `type Age int` does not satisfy `int`; it does satisfy `~int`.

`interface { ~int | ~int64 | ~float64 }` is how you write "numeric" without
`cmp.Ordered`. Unions are the constraint; `~` is the underlying-type match.
</details>

### Can a method have its own type parameters?

<details>
<summary>Answer</summary>

No. A method may use the type parameters of its receiver (`func (s *Set[T])
Add(v T)`), but `func (s *Set[T]) Convert[U any](...)` is not allowed.

The workaround is a top-level function: `func Convert[T, U any](s []T, f
func(T) U) []U`.
</details>

### Generic type or interface?

<details>
<summary>Answer</summary>

An interface is one type at runtime, with a method table. A generic is many
types at compile time, with no boxing for `First[int]`.

Use an interface when callers share behaviour (`io.Reader`). Use a type
parameter when you need the concrete type back (`First`, `Set[T]`, or anything
that would otherwise be `any` plus a type assertion).
</details>

### What is instantiation?

<details>
<summary>Answer</summary>

Turning `Set[T]` into `Set[int]`. Each instantiation is a distinct type:
`Set[int]` and `Set[string]` cannot be assigned to each other.

The compiler generates (or shares) specialised code. You cannot instantiate
with a type that fails the constraint.
</details>
