// Command progress reports how many exercises you have solved.
//
// It parses the task header of every exercise file, runs the exercise test
// suite, and prints a per-topic table broken down by difficulty. A task counts
// as solved when every top-level test named after it passes.
//
//	make progress                # every topic
//	make progress TOPIC=slices   # one topic
//	go run ./cmd/progress -v     # list every task and its status
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const exercisesDir = "exercises"

var levels = []string{"easy", "medium", "hard"}

type task struct {
	Topic  string
	Number int
	Name   string
	Level  string
	Type   string
	File   string
	Solved bool
	Ran    bool
}

var (
	taskHeaderRe = regexp.MustCompile(`^// --- Task (\d+): (.+?) -*$`)
	taskMetaRe   = regexp.MustCompile(`^// Level: (easy|medium|hard) \| Type: (implement|fix|predict)$`)
)

func main() {
	verbose := flag.Bool("v", false, "list every task and its status")
	topic := flag.String("topic", "", "limit the report to one topic")
	flag.Parse()

	root, err := repoRoot()
	if err != nil {
		fail(err)
	}

	tasks, err := collectTasks(root, *topic)
	if err != nil {
		fail(err)
	}
	if len(tasks) == 0 {
		if *topic != "" {
			fail(fmt.Errorf("no tasks found for topic %q", *topic))
		}
		fail(fmt.Errorf("no tasks found under %s", exercisesDir))
	}

	results, err := runTests(root, *topic)
	if err != nil {
		fail(err)
	}
	applyResults(tasks, results)

	report(os.Stdout, tasks, *verbose)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "progress:", err)
	os.Exit(1)
}

// repoRoot walks up from the working directory looking for go.mod, so the
// command works from anywhere in the repository.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above the working directory")
		}
		dir = parent
	}
}

func collectTasks(root, topic string) ([]*task, error) {
	base := filepath.Join(root, exercisesDir)
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, err
	}

	var tasks []*task
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if topic != "" && e.Name() != topic {
			continue
		}

		files, err := filepath.Glob(filepath.Join(base, e.Name(), "*.go"))
		if err != nil {
			return nil, err
		}
		sort.Strings(files)

		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			found, err := parseTasks(e.Name(), f)
			if err != nil {
				return nil, err
			}
			tasks = append(tasks, found...)
		}
	}

	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].Topic != tasks[j].Topic {
			return tasks[i].Topic < tasks[j].Topic
		}
		return tasks[i].Number < tasks[j].Number
	})
	return tasks, nil
}

// parseTasks reads the task headers out of one exercise file. A file may hold
// more than one task, though the convention is one.
func parseTasks(topic, path string) ([]*task, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var (
		tasks   []*task
		pending *task
	)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), " ")

		if m := taskHeaderRe.FindStringSubmatch(line); m != nil {
			n, err := strconv.Atoi(m[1])
			if err != nil {
				return nil, fmt.Errorf("%s: bad task number %q", path, m[1])
			}
			pending = &task{Topic: topic, Number: n, Name: strings.TrimSpace(m[2]), File: path}
			continue
		}

		if pending == nil {
			continue
		}
		if m := taskMetaRe.FindStringSubmatch(line); m != nil {
			pending.Level, pending.Type = m[1], m[2]
			tasks = append(tasks, pending)
			pending = nil
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// testResult is the subset of `go test -json` we care about.
type testResult struct {
	Action  string
	Package string
	Test    string
}

// runTests reports, per package, whether each top-level test passed.
func runTests(root, topic string) (map[string]map[string]bool, error) {
	pattern := "./" + exercisesDir + "/..."
	if topic != "" {
		pattern = "./" + exercisesDir + "/" + topic + "/..."
	}

	cmd := exec.Command("go", "test", "-json", "-count=1", "-timeout", "600s", pattern)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		// A failing test suite is the normal case here, so only a hard failure -
		// a build error, say - is worth reporting.
		if ok := asExitError(err, &exitErr); !ok || len(out) == 0 {
			return nil, fmt.Errorf("running the tests failed: %w\n%s", err, stderrOf(err))
		}
	}

	results := make(map[string]map[string]bool)
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for dec.More() {
		var r testResult
		if err := dec.Decode(&r); err != nil {
			return nil, fmt.Errorf("parsing test output: %w", err)
		}
		if r.Test == "" || strings.Contains(r.Test, "/") {
			continue // package-level event, or a subtest
		}

		switch r.Action {
		case "pass", "fail":
			pkg := path(r.Package)
			if results[pkg] == nil {
				results[pkg] = make(map[string]bool)
			}
			results[pkg][r.Test] = r.Action == "pass"
		}
	}

	return results, nil
}

func asExitError(err error, target **exec.ExitError) bool {
	e, ok := err.(*exec.ExitError)
	if ok {
		*target = e
	}
	return ok
}

func stderrOf(err error) string {
	if e, ok := err.(*exec.ExitError); ok {
		return string(e.Stderr)
	}
	return ""
}

// path turns a package path such as goprep/exercises/slices into its topic name.
func path(pkg string) string {
	parts := strings.Split(pkg, "/")
	return parts[len(parts)-1]
}

// applyResults marks a task solved when every top-level test named for it passed.
// Tests are matched by the TestNN_ prefix, so Test03_DedupInPlace and
// Test03_DedupInPlaceDoesNotAllocate both belong to task 3.
func applyResults(tasks []*task, results map[string]map[string]bool) {
	for _, t := range tasks {
		prefix := fmt.Sprintf("Test%02d_", t.Number)

		solved, ran := true, false
		for name, passed := range results[t.Topic] {
			if !strings.HasPrefix(name, prefix) {
				continue
			}
			ran = true
			if !passed {
				solved = false
			}
		}

		t.Ran = ran
		t.Solved = ran && solved
	}
}

func report(w *os.File, tasks []*task, verbose bool) {
	topics := make([]string, 0)
	byTopic := make(map[string][]*task)
	for _, t := range tasks {
		if _, ok := byTopic[t.Topic]; !ok {
			topics = append(topics, t.Topic)
		}
		byTopic[t.Topic] = append(byTopic[t.Topic], t)
	}

	fmt.Fprintf(w, "%-14s %8s  %s\n", "TOPIC", "SOLVED", header())
	fmt.Fprintln(w, strings.Repeat("-", 62))

	for _, topic := range topics {
		group := byTopic[topic]
		fmt.Fprintf(w, "%-14s %8s  %s\n", topic, ratio(group), levelColumns(group))

		if !verbose {
			continue
		}
		for _, t := range group {
			fmt.Fprintf(w, "    %-3s %-32s %-8s %-9s %s\n",
				fmt.Sprintf("%02d", t.Number), t.Name, t.Level, t.Type, status(t))
		}
	}

	fmt.Fprintln(w, strings.Repeat("-", 62))
	fmt.Fprintf(w, "%-14s %8s  %s\n", "TOTAL", ratio(tasks), levelColumns(tasks))

	if !verbose {
		fmt.Fprintln(w, "\nRun with -v to list every task: go run ./cmd/progress -v")
	}
}

func header() string {
	cols := make([]string, 0, len(levels))
	for _, l := range levels {
		cols = append(cols, fmt.Sprintf("%9s", strings.ToUpper(l)))
	}
	return strings.Join(cols, " ")
}

func levelColumns(tasks []*task) string {
	cols := make([]string, 0, len(levels))
	for _, l := range levels {
		var group []*task
		for _, t := range tasks {
			if t.Level == l {
				group = append(group, t)
			}
		}
		cols = append(cols, fmt.Sprintf("%9s", ratio(group)))
	}
	return strings.Join(cols, " ")
}

func ratio(tasks []*task) string {
	solved := 0
	for _, t := range tasks {
		if t.Solved {
			solved++
		}
	}
	return fmt.Sprintf("%d/%d", solved, len(tasks))
}

func status(t *task) string {
	switch {
	case t.Solved:
		return "solved"
	case !t.Ran:
		return "no test found"
	default:
		return "todo"
	}
}
