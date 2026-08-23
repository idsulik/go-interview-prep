# Adding a task or a topic

The ready topics (`slices`, `maps`, `strings`, `structs`, `interfaces`, `errors`, `closures`, `generics`, `concurrency`, `contextpkg`, `syncprim`, `stdlib`) are the
template. Everything below is what the tooling and CI already assume, so a task
that follows it needs no extra wiring.

## Layout

```
exercises/<topic>/doc.go                    package comment, how to run the topic
exercises/<topic>/README.md                 task table plus hints
exercises/<topic>/NN_snake_case.go          the task
exercises/<topic>/NN_snake_case_test.go     its tests
exercises/<topic>/helpers_test.go           helpers shared inside the topic
solutions/<topic>/NN_snake_case.go          the reference solution, with the interview note
docs/theory/<topic>.md                      the theory Q&A
```

One topic is one Go package, named after the directory. Standard library names
(`errors`, `sync`) are fine: a package's own name is not an identifier inside its
files, so importing the same-named standard package still works.

Test files live **only** under `exercises/`. `solutions/` holds implementation
files with the same names, and nothing else.

## The task header

The progress tracker parses `Task`, `Level` and `Type` out of this, so the first
two lines have to match exactly - a task number of two digits, and the metadata
line immediately after the header rule.

```go
// --- Task 03: DedupInPlace ---------------------------------------------------
// Level: medium | Type: implement
//
// One or two sentences on what to do, in the imperative.
//
// Requirements:
//   - the constraints the tests actually check
//   - edge cases, spelled out: nil, empty, zero, negative
func DedupInPlace(s []int) []int {
	// TODO: implement DedupInPlace
	return nil
}
```

Do not put an interview note in the exercise file - it is a hint. Put it in the
matching `solutions/<topic>/NN_snake_case.go` header instead: what the
interviewer is really probing, or the follow-up this task sets up.

### Requirements specify *what*, not *how*

Keep the requirements a black-box contract. The tests, the README hint, and
`docs/theory/<topic>.md` are where the *how* and the *why* live.

- Spell out what the tests check: complexity, allocations, edge cases (`nil`,
  empty, zero, negative), and concurrency (`no data race`, `readers must not
  block each other`). Expected input/output is fine: `IntValue((*int)(nil)) is
  0, false`.
- Do not name a stdlib helper or type unless it is already in the signature.
  `sync.RWMutex`, `strings.Builder`, `strings.Join` belong in the hint.
- Do not describe the algorithm. `exactly one allocation` and
  `O(min(len(a), len(b))) time` are contracts; `size the slice up front` and
  `iterate the smaller map` are not.
- Do not teach the language fact the task is there to uncover. `item == nil`,
  `using a type switch`, `a typed nil is not a nil interface`, `ranging a nil
  channel blocks forever`, and `pointer receiver for a reason` are all spoilers.

`fix` tasks often have no Requirements list. The prose still follows the same
rule: state the observable failure (`the test fails for names that are in the
store`, `Squares never returns`, `a goroutine leak`), never the mechanism
(`blocked on send`, `return err is a typed nil`).

`Level` is `easy`, `medium` or `hard`. `Type` is `implement`, `fix` or `predict`.
Aim for roughly 5 `implement`, 2 `fix` and 2 `predict` per topic, spread about
3 easy / 4 medium / 2 hard.

Tests are named `TestNN_Something`, and every top-level test whose name starts
with `TestNN_` counts towards task `NN`.

## Stubs never panic

Return the zero value with a `// TODO:` comment instead:

```go
func Merge(a, b []int) []int {
	// TODO: implement Merge
	return nil
}
```

A `panic` in a stub takes down the whole test binary, so the first unsolved task
would hide every other result and break `make progress`. A zero value lets every
test run and report its own `got`/`want`.

The flip side: tests must not blow up on a zero value. Check for `nil` before
writing to a returned map or indexing a returned slice, and use `t.Fatal` with an
explanation rather than letting the test panic.

## Writing the tests

- Standard library `testing` only. No assertion libraries, no new dependencies.
- Table-driven, with a named case per edge case.
- Failure messages say what was called, what came back, and what was wanted -
  and, where it helps, *why* it is wrong: "8 increments were lost, so the updates
  are not synchronised" beats "got 9992, want 10000".
- Assert the contract, never the implementation, so a different correct solution
  still passes.
- Test the requirements the header promises. If it says "zero allocations", check
  with `testing.AllocsPerRun`; if it says "reuses the backing array", compare
  element addresses.
- Allocation counts are unreliable under the race detector. Guard those
  assertions:

  ```go
  if buildinfo.RaceEnabled {
      t.Skip("allocation counts are not reliable under the race detector")
  }
  ```

- Anything concurrent needs a timeout, so a deadlocked solution fails with an
  explanation instead of hanging. Copy `runWithTimeout` from
  `exercises/concurrency/helpers_test.go`.
- No flaky tests. Repeat a test that depends on scheduling (`for i := 0; i < 50;
  i++`) rather than trusting one run, and check with
  `VERIFY_FLAGS="-count=5" make verify`.

## `fix` tasks

The header describes the symptom, not the diagnosis. "Looks reasonable, the test
fails" is enough; naming the missing `close`, the copied WaitGroup, or the typed
nil gives the exercise away.

The planted bug must be realistic, must compile, and must fail *deterministically*
- either a wrong value, or a hang that a timeout catches. A bug that only shows up
one run in fifty makes a bad exercise.

A bug that `go vet` catches is a good exercise (task 07 in `syncprim` is a copied
WaitGroup), which is why `make vet` skips `exercises/`. Check with
`make vet-exercises` that your bug is where you think it is.

Data races belong here too: say so in the header and point at
`make test-race TOPIC=<topic>`.

Never plant a bug whose failure mode is a fatal runtime throw - `concurrent map
writes`, for example. Those cannot be recovered and they take the test binary with
them.

## `predict` tasks

The snippet must be real, executable code, and it prints one line per event. The
learner fills in a package-level `AnswerNN`:

```go
var Answer08 = []string{
	// TODO: write your prediction here, one line per printed line.
}

func snippet08() { /* real code that prints */ }
```

The test runs it and compares:

```go
func Test08_PredictAppend(t *testing.T) {
	got := predicttest.Capture(snippet08)
	if d := predicttest.Diff("Answer08", Answer08, got); d != "" {
		t.Error(d)
	}
}
```

Use `predicttest.DiffUnordered` when the order genuinely is not guaranteed - map
iteration, several goroutines printing - and say so in the task header.

Two rules:

- **The snippet must be deterministic**, or explicitly unordered. Do not rely on
  values that are implementation details, such as `cap` after a reallocation.
- **Do not put the answer in the task file.** The example in the TODO comment must
  show the *format*, never a real line of the output. `predicttest` never reveals
  the actual output either, unless `GOPREP_REVEAL=1` is set.

To find out what a snippet really prints while you are writing the solution, add a
throwaway test that dumps `predicttest.Capture(snippetNN)` and delete it
afterwards.

## Before you open a pull request

```console
make fmt
make vet
make build      # every stub compiles
make test       # unsolved tasks fail, with readable messages, and nothing panics
make verify     # the solutions pass, with -race
make progress   # your new tasks appear, with the right level and type
```

`make verify` is the important one: it copies `solutions/` over `exercises/` in a
temporary directory and runs the exercise tests there, which is the only thing
that proves your task is solvable and your test is right.

Also update, in the same change:

- `exercises/<topic>/README.md` - the task table and a hint for the new task
- the topic table in the root `README.md`, if a topic changed status
- `docs/theory/<topic>.md`, if the task leans on a fact worth writing down
