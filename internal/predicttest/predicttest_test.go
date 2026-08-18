package predicttest

import (
	"fmt"
	"strings"
	"testing"
)

func TestCaptureSplitsLines(t *testing.T) {
	got := Capture(func() {
		fmt.Println("first")
		fmt.Println("second")
	})

	want := []string{"first", "second"}
	if !equal(got, want) {
		t.Errorf("Capture = %q, want %q", got, want)
	}
}

func TestCaptureNoOutput(t *testing.T) {
	if got := Capture(func() {}); len(got) != 0 {
		t.Errorf("Capture of a silent function = %q, want no lines", got)
	}
}

func TestDiffMatch(t *testing.T) {
	if d := Diff("Answer01", []string{"a", "b"}, []string{"a", "b"}); d != "" {
		t.Errorf("Diff on equal input = %q, want empty", d)
	}
}

func TestDiffEmptyPredictionDoesNotLeakOutput(t *testing.T) {
	d := Diff("Answer01", nil, []string{"secret"})
	if d == "" {
		t.Fatal("Diff on an empty prediction returned no message")
	}
	if strings.Contains(d, "secret") {
		t.Errorf("Diff leaked the actual output: %q", d)
	}
}

func TestDiffMismatchDoesNotLeakOutput(t *testing.T) {
	d := Diff("Answer01", []string{"guess"}, []string{"secret"})
	if strings.Contains(d, "secret") {
		t.Errorf("Diff leaked the actual output: %q", d)
	}
	if !strings.Contains(d, "guess") {
		t.Errorf("Diff should echo your own prediction back, got %q", d)
	}
}

func TestDiffRevealShowsOutput(t *testing.T) {
	t.Setenv(revealEnv, "1")

	d := Diff("Answer01", []string{"guess"}, []string{"secret"})
	if !strings.Contains(d, "secret") {
		t.Errorf("with %s=1 the actual output should be shown, got %q", revealEnv, d)
	}
}

func TestDiffUnorderedIgnoresOrder(t *testing.T) {
	if d := DiffUnordered("Answer01", []string{"b", "a"}, []string{"a", "b"}); d != "" {
		t.Errorf("DiffUnordered on a reordered match = %q, want empty", d)
	}
}

func TestDiffUnorderedCountsDuplicates(t *testing.T) {
	if d := DiffUnordered("Answer01", []string{"a", "a"}, []string{"a"}); d == "" {
		t.Error("DiffUnordered treated a multiset mismatch as a match")
	}
}

func TestDiffUnorderedDoesNotLeakOutput(t *testing.T) {
	d := DiffUnordered("Answer01", []string{"guess"}, []string{"secret"})
	if strings.Contains(d, "secret") {
		t.Errorf("DiffUnordered leaked the actual output: %q", d)
	}
}
