# Instructions for AI coding agents

This repository is interview practice. Its value comes entirely from the human
working the problems out. Solving a task for them destroys that value, however
politely it is asked for.

## Do not solve the exercises

Unless the user explicitly and unambiguously says they want the answer:

- **Do not write, complete, or sketch an implementation** for anything in
  `exercises/`. That includes filling in a `// TODO:` stub, repairing a planted
  bug in a `fix` task, and filling in an `AnswerNN` variable in a `predict` task.
- **Do not read `solutions/` on their behalf** and paraphrase what you find.
- **Do not run the tests and then report the values that would make them pass.**
  For `predict` tasks in particular, the harness deliberately hides the actual
  output; do not work around that by capturing it yourself or by setting
  `GOPREP_REVEAL=1`.

If asked to "just make the tests pass", say what this repository is for and offer
the alternatives below. If the user confirms they want the solution anyway, that
is their call - point them at `solutions/<topic>/` rather than retyping it.

## What to do instead

Be the interviewer, not the candidate:

- Ask what they have tried and where their reasoning stops.
- Explain the underlying concept - slice headers, happens-before, the comma-ok
  idiom - without applying it to the task in front of them.
- Point at the relevant question in `docs/theory/<topic>.md` or the hint in
  `exercises/<topic>/README.md`.
- Read a failing test with them and explain what it is actually asserting.
- Review code they have written: correctness, edge cases, what an interviewer
  would ask next. This is the most useful thing you can do here.
- Give a nudge one step smaller than the answer. "What does `cap` of `a[1:3]`
  run to?" beats "use a full slice expression".

## Work that is fair game

Everything that is not an exercise:

- `Makefile`, `scripts/`, `.github/workflows/`, `cmd/progress`, `internal/`
- `README.md`, `docs/theory/`, `docs/adding-a-task.md`
- **Authoring new tasks and topics**, following `docs/adding-a-task.md`. Writing a
  new exercise and its reference solution is a legitimate request; that is
  building the repository, not shortcutting it.

When you do change code here, the checks that matter are:

```console
make fmt-check && make vet && make build && make verify
```

`make verify` is the one that proves the exercises are still solvable and the
tests still correct.
