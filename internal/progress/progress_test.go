package progress

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseTasks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "01_sample.go")
	content := `package slices

// --- Task 01: RemoveAt -------------------------------------------------------
// Level: easy | Type: implement
//
// Remove the element at index i.
func RemoveAt(s []int, i int) []int {
	return nil
}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	tasks, err := ParseTasks("slices", path)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 {
		t.Fatalf("got %d tasks, want 1", len(tasks))
	}
	task := tasks[0]
	if task.Number != 1 || task.Name != "RemoveAt" {
		t.Fatalf("unexpected task: %+v", task)
	}
	if task.Level != "easy" || task.Type != "implement" {
		t.Fatalf("unexpected meta: level=%s type=%s", task.Level, task.Type)
	}
}

func TestParseDescription(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "03_sample.go")
	content := `package slices

// --- Task 03: DedupInPlace ---------------------------------------------------
// Level: medium | Type: implement
//
// s is sorted in ascending order.
//
// Requirements:
//   - O(n) time
func DedupInPlace(s []int) []int {
	return nil
}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	desc, err := ParseDescription(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(desc, "sorted in ascending order") {
		t.Fatalf("description missing content: %q", desc)
	}
	if !strings.Contains(desc, "O(n) time") {
		t.Fatalf("description missing requirements: %q", desc)
	}
}

func TestParseTestOutput(t *testing.T) {
	out := `{"Action":"run","Package":"goprep/exercises/slices","Test":"Test03_DedupInPlace"}
{"Action":"pass","Package":"goprep/exercises/slices","Test":"Test03_DedupInPlace"}
{"Action":"run","Package":"goprep/exercises/slices","Test":"Test03_DedupInPlace/sub"}
{"Action":"pass","Package":"goprep/exercises/slices","Test":"Test03_DedupInPlace/sub"}
{"Action":"run","Package":"goprep/exercises/slices","Test":"Test04_Rotate"}
{"Action":"fail","Package":"goprep/exercises/slices","Test":"Test04_Rotate"}
`

	var events []TestEvent
	results, err := ParseTestOutput([]byte(out), func(e TestEvent) {
		events = append(events, e)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 6 {
		t.Fatalf("got %d events, want 6", len(events))
	}
	if results["slices"]["Test03_DedupInPlace"] != true {
		t.Fatal("Test03 should pass")
	}
	if results["slices"]["Test04_Rotate"] != false {
		t.Fatal("Test04 should fail")
	}
	if _, ok := results["slices"]["Test03_DedupInPlace/sub"]; ok {
		t.Fatal("subtests should be ignored")
	}
}

func TestApplyResults(t *testing.T) {
	tasks := []*Task{
		{Topic: "slices", Number: 3, Name: "DedupInPlace"},
		{Topic: "slices", Number: 4, Name: "Rotate"},
	}
	results := map[string]map[string]bool{
		"slices": {
			"Test03_DedupInPlace":        true,
			"Test03_DedupInPlaceNoAlloc": true,
			"Test04_Rotate":              false,
		},
	}
	ApplyResults(tasks, results)

	if !tasks[0].Solved || !tasks[0].Ran {
		t.Fatal("task 03 should be solved")
	}
	if tasks[1].Solved || !tasks[1].Ran {
		t.Fatal("task 04 should be todo")
	}
}

func TestFilterTasks(t *testing.T) {
	tasks := []*Task{
		{Topic: "slices", Number: 1, Level: "easy", Type: "implement", Solved: true, Ran: true},
		{Topic: "maps", Number: 1, Level: "easy", Type: "implement", Ran: true},
	}

	filtered := FilterTasks(tasks, "slices", "easy", "implement", "solved")
	if len(filtered) != 1 || filtered[0].Number != 1 {
		t.Fatalf("unexpected filter result: %+v", filtered)
	}
}
