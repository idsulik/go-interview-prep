# go-interview-prep

Practice for a Go interview by writing Go, not by reading about it.

Clone the repository, open a task file, read what it asks for, write the code,
and run the tests. Every task is a real interview question, every test tells you
precisely what went wrong, and every task has a reference solution you can read
once you have earned it.

No dependencies. Nothing to install beyond a Go toolchain.

```console
git clone https://github.com/<you>/go-interview-prep.git
cd go-interview-prep
make test TOPIC=slices
```

## The four kinds of task

Interviews are not only "implement this function", so neither is this
repository.

| Type | What you do | How you check |
|---|---|---|
| `implement` | Fill in a stub | The test asserts the contract |
| `fix` | Find and repair a planted bug | The test fails until you fix it |
| `predict` | Write down what a snippet prints | The test runs it and compares |
| `theory` | Answer a question, then unfold the answer | `docs/theory/<topic>.md` |

Every task opens with a header that tells you the level, the type, and the exact
requirements:

```go
// --- Task 03: DedupInPlace ---------------------------------------------------
// Level: medium | Type: implement
//
// s is sorted in ascending order. Remove consecutive duplicates in place and
// return the truncated slice, so that every value appears exactly once.
//
// Requirements:
//   - O(n) time, O(1) extra space
//   - zero allocations: reuse the existing backing array
func DedupInPlace(s []int) []int {
	// TODO: implement DedupInPlace
	return nil
}
```

Levels are `easy`, `medium` and `hard`, and they are mixed inside every topic -
so the same topic is useful whether you are preparing for your first Go job or
for a staff interview.

### About `predict` tasks

The snippet in the file is real, runnable code. You write your prediction into a
variable, one string per printed line:

```go
var Answer08 = []string{
	"s [1 2] len 2 cap 4",
	// ...
}
```

The test runs the snippet, captures what it actually printed, and compares. When
you are wrong it tells you how many lines were printed and which one you got
wrong first - but **not** what the right output was, because that would end the
exercise. When you want to give up:

```console
GOPREP_REVEAL=1 make test TOPIC=slices
```

## Commands

```console
make test                  # run every exercise test
make test TOPIC=slices      # run one topic
make test-race             # run with the race detector
make progress              # how far along you are
make bench                 # benchmarks
make help                  # everything, with explanations
```

Some tasks only fail under the race detector and say so in their header. For the
concurrency topics, run both:

```console
make test TOPIC=syncprim
make test-race TOPIC=syncprim
```

## Web UI

![Web UI: task list, editor, and progress dashboard](docs/images/web-ui.png)

Run the exercises in a browser: task list, filters, search, progress dashboard,
Monaco code editor, markdown theory, deep links (`#/slices/03`), keyboard shortcuts,
and light/dark theme — without opening an IDE. Run `make fetch-monaco` once for
offline editor support (Docker builds fetch it automatically).

```console
make server
# open http://localhost:8080
```

Or with Docker (workspace persisted in a volume):

```console
make docker-up
# open http://localhost:8080
make docker-down
```

The server copies `exercises/` into a local workspace (`.goprep-data/` by default,
or `/data` in Docker) and syncs new topics and test files from the repository on
each start, while keeping your solutions and progress cache across restarts.
Progress is computed by running tests, same as `make progress`.

You can always fall back to plain Go:

```console
go test ./exercises/slices/
go test -race -run Test06 ./exercises/syncprim/
go test -v -run Test03_DedupInPlace ./exercises/slices/
```

## Tracking progress

```console
$ make progress
TOPIC            SOLVED       EASY    MEDIUM      HARD
--------------------------------------------------------------
concurrency         4/9        3/3       1/4       0/2
maps                0/9        0/3       0/4       0/2
slices              9/9        3/3       4/4       2/2
syncprim            0/9        0/3       0/4       0/2
--------------------------------------------------------------
TOTAL              13/36       6/12      5/16       2/8
```

`go run ./cmd/progress -v` lists every individual task with its level, type and
status.

## Topics

Twelve topics are complete. The rest are planned, and
[docs/adding-a-task.md](docs/adding-a-task.md) is the template for filling them
in - contributions welcome.

| # | Topic | Status | What it covers |
|---|---|---|---|
| 01 | [`slices`](exercises/slices) | ready | backing array, append and aliasing, copy, capacity growth, in-place algorithms |
| 02 | [`maps`](exercises/maps) | ready | nil map, comma-ok, iteration order, maps as sets, deterministic output |
| 03 | [`strings`](exercises/strings) | ready | bytes vs runes, UTF-8, `strings.Builder`, immutability |
| 04 | [`structs`](exercises/structs) | ready | value semantics, comparability, embedding, tags, size and padding |
| 05 | [`interfaces`](exercises/interfaces) | ready | nil interface vs nil pointer, method sets, receivers, type switch |
| 06 | [`errors`](exercises/errors) | ready | sentinels, `%w`, `errors.Is`/`As`, custom types, panic/recover, defer order |
| 07 | [`closures`](exercises/closures) | ready | loop variable capture, defer argument evaluation, named returns |
| 08 | [`generics`](exercises/generics) | ready | type parameters, constraints, generic containers |
| 09 | [`concurrency`](exercises/concurrency) | ready | goroutines, channels, close, select, timeout receive, context, non-blocking send, leaks and deadlocks |
| 10 | [`contextpkg`](exercises/contextpkg) | ready | cancellation, timeouts, parent/child trees, `WithValue` and its limits |
| 11 | [`syncprim`](exercises/syncprim) | ready | `Mutex`, `RWMutex`, `atomic`, `Once`, data races, copied locks |
| 12 | [`stdlib`](exercises/stdlib) | ready | `sort`, `encoding/json`, `io.Reader`/`Writer`, `time`, table tests |
| 13 | `patterns` | planned | worker pool, fan-in/fan-out, pipeline, semaphore, rate limiter, or-done |
| 14 | `runtime` | planned | stack vs heap, escape analysis, GC, `GOMAXPROCS`, happens-before |
| 15 | `algorithms` | planned | two pointers, sliding window, binary search, LRU, stack/queue |

A suggested order: `slices` and `maps` first, since they come up in every
interview regardless of level, then `strings`, then `structs`, then
`interfaces`, then `errors`, then `closures`, then `generics`, then `concurrency`,
then `contextpkg`, then `syncprim`, then `stdlib`.

## Repository layout

```
exercises/<topic>/     the tasks and all of the tests - this is where you work
solutions/<topic>/     reference solutions, with commentary on why
docs/theory/           Q&A cheat sheets per topic, for what code cannot check
cmd/progress/          the progress tracker
cmd/server/            the web UI server
internal/              test helpers shared by the topics
```

Test files live only under `exercises/`. `make verify` copies the reference
solutions over the exercise files in a temporary directory and runs the same
tests there with `-race`, which is what proves every task is solvable and every
test is correct. CI runs it on every push, so the exercises cannot rot.

## Solutions

`solutions/<topic>/` mirrors `exercises/<topic>/` file for file. Each solution
carries comments explaining the reasoning, an interview note on what the
question is actually probing, and for `fix` tasks it states what the bug was and
why it was wrong.

Reading one is not cheating - reading one *first* is. Get the test to fail in a
way you understand before you go looking.

## Turning off AI help

An AI autocomplete will finish `DedupInPlace` before you have finished reading
the task, which wastes the exercise. This repository ships configuration to keep
assistants out of `exercises/` and `solutions/`, scoped to this repository only -
your global settings are untouched.

Applied automatically when you open the folder:

| File | Tool | Effect |
|---|---|---|
| `.cursorignore` | Cursor | Excludes both directories from indexing and from AI features, Tab included |
| `.aiignore` | JetBrains AI Assistant | Excludes them from context and completion |
| `.aiexclude` | Gemini Code Assist | Excludes them from context and completion |
| `.vscode/settings.json` | VS Code | Turns off Copilot ghost text and inline suggestions for this workspace |
| `AGENTS.md`, `CLAUDE.md`, `.github/copilot-instructions.md` | Chat agents | Tells the agent to act as the interviewer and not to solve the tasks |

Two things you have to do yourself, because no file in a repository can do them:

- **GitHub Copilot content exclusion** is configured on GitHub, not in the repo:
  repository *Settings → Copilot → Content exclusion* (or the same page at the
  organisation level). The workspace setting above stops the suggestions locally;
  this stops the code being sent at all.
- **Any assistant not listed above.** Check whether it honours one of the ignore
  files, and if not, turn off inline completion while you work here.

None of this is enforcement - the ignore files are honoured by the tools, not
imposed on them, and an agent can be talked out of an instruction file. If you
want a hard guarantee, work through the exercises with completion switched off
entirely.

Going the other way is easy too: delete `.vscode/settings.json`, or drop a line
from `.cursorignore`, when you want help with a specific topic.

## Notes

The module is named `goprep`, which keeps the import paths in the tests short.
Since the repository has no external dependencies, a clone builds and tests
anywhere regardless of the module name - nothing here needs to be resolved over
the network.

The one thing a short name gives up is being fetchable as a dependency: `go get`
needs a module path that maps to a URL. Nobody imports these exercises as a
library, so that costs nothing - but if you want the conventional path anyway:

```console
go mod edit -module github.com/<you>/go-interview-prep
grep -rl '"goprep/internal' --include='*.go' . \
	| xargs sed -i '' 's|"goprep/internal|"github.com/<you>/go-interview-prep/internal|g'
make build && make verify
```

`.golangci.yml` is provided for anyone who already has `golangci-lint`. Nothing
in this repository installs it, and it is not a module dependency.

`make vet` deliberately skips `exercises/`: some `fix` tasks contain exactly the
kind of bug `go vet` is built to catch, and reporting them would give the answer
away. Use `make vet-exercises` when you want that hint.
