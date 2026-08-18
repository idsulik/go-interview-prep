// Package predicttest supports the "predict the output" exercises.
//
// A predict task ships a real, runnable snippet. You write down the output you
// expect; the test runs the snippet, captures what it actually printed, and
// compares the two.
//
// The failure message deliberately does not show you the actual output - that
// would hand you the answer on the first run. It tells you how many lines were
// printed and which line you got wrong first. When you want to see the real
// output, set GOPREP_REVEAL=1:
//
//	GOPREP_REVEAL=1 make test TOPIC=slices
//
// The reference answers also live under solutions/.
package predicttest

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// revealEnv is the environment variable that unlocks the actual output in
// failure messages.
const revealEnv = "GOPREP_REVEAL"

// Capture runs f and returns everything it printed to os.Stdout, split into
// lines with the trailing newline removed. f must not leave goroutines running
// that still print after it returns.
func Capture(f func()) []string {
	original := os.Stdout

	r, w, err := os.Pipe()
	if err != nil {
		panic("predicttest: cannot create pipe: " + err.Error())
	}
	os.Stdout = w

	done := make(chan string, 1)
	go func() {
		var sb strings.Builder
		_, _ = io.Copy(&sb, r)
		done <- sb.String()
	}()

	func() {
		defer func() {
			os.Stdout = original
			_ = w.Close()
		}()
		f()
	}()

	out := <-done
	_ = r.Close()

	return splitLines(out)
}

func splitLines(s string) []string {
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// Diff compares your prediction against what the snippet printed, in order. It
// returns an empty string when they match and a report otherwise. The name
// argument is the variable you filled in, e.g. "Answer08".
func Diff(name string, want, got []string) string {
	if len(want) == 0 {
		return empty(name, "in the order they are printed")
	}
	if equal(want, got) {
		return ""
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%s does not match what the snippet printed.\n", name)
	fmt.Fprintf(&sb, "  you predicted:   %d line(s)\n", len(want))
	fmt.Fprintf(&sb, "  snippet printed: %d line(s)\n", len(got))

	if i := firstMismatch(want, got); i >= 0 {
		if i < len(want) {
			fmt.Fprintf(&sb, "  first wrong line: %d (you predicted %q)\n", i+1, want[i])
		} else {
			fmt.Fprintf(&sb, "  your prediction stops after line %d\n", len(want))
		}
	}
	sb.WriteString(reveal(want, got))

	return sb.String()
}

// DiffUnordered is Diff for snippets whose line order is not guaranteed, such
// as output produced by several goroutines. It compares the lines as a multiset:
// every predicted line must appear the same number of times, in any order.
func DiffUnordered(name string, want, got []string) string {
	if len(want) == 0 {
		return empty(name, "in any order - this snippet does not guarantee one")
	}

	sortedWant := sortedCopy(want)
	sortedGot := sortedCopy(got)
	if equal(sortedWant, sortedGot) {
		return ""
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%s does not match what the snippet printed (compared ignoring order).\n", name)
	fmt.Fprintf(&sb, "  you predicted:   %d line(s)\n", len(want))
	fmt.Fprintf(&sb, "  snippet printed: %d line(s)\n", len(got))

	if extra := subtract(sortedWant, sortedGot); len(extra) > 0 {
		fmt.Fprintf(&sb, "  you predicted %d line(s) that were never printed, the first being %q\n", len(extra), extra[0])
	}
	if missing := subtract(sortedGot, sortedWant); len(missing) > 0 {
		fmt.Fprintf(&sb, "  the snippet printed %d line(s) you did not predict\n", len(missing))
	}
	sb.WriteString(reveal(sortedWant, sortedGot))

	return sb.String()
}

func empty(name, ordering string) string {
	return fmt.Sprintf("%s is still empty. Read the snippet, work out what it prints, "+
		"and write one string per printed line, %s.\n%s", name, ordering, hint())
}

func hint() string {
	if revealing() {
		return ""
	}
	return fmt.Sprintf("  (the actual output is withheld on purpose - set %s=1 to see it)\n", revealEnv)
}

func revealing() bool {
	v := os.Getenv(revealEnv)
	return v != "" && v != "0" && v != "false"
}

func reveal(want, got []string) string {
	if !revealing() {
		return hint()
	}
	return fmt.Sprintf("\nyour prediction:\n%s\nactual output:\n%s", indent(want), indent(got))
}

func sortedCopy(s []string) []string {
	out := append([]string(nil), s...)
	sort.Strings(out)
	return out
}

// subtract returns the elements of a that are not matched by an element of b,
// treating both as multisets. Both must be sorted.
func subtract(a, b []string) []string {
	counts := make(map[string]int, len(b))
	for _, s := range b {
		counts[s]++
	}

	var out []string
	for _, s := range a {
		if counts[s] > 0 {
			counts[s]--
			continue
		}
		out = append(out, s)
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// firstMismatch returns the index of the first differing line, or -1 when one
// slice is a prefix of the other and they have the same length.
func firstMismatch(want, got []string) int {
	n := len(want)
	if len(got) < n {
		n = len(got)
	}
	for i := 0; i < n; i++ {
		if want[i] != got[i] {
			return i
		}
	}
	if len(want) != len(got) {
		return n
	}
	return -1
}

func indent(lines []string) string {
	if len(lines) == 0 {
		return "  (nothing)\n"
	}
	var sb strings.Builder
	for i, l := range lines {
		fmt.Fprintf(&sb, "  %2d | %s\n", i+1, l)
	}
	return sb.String()
}
