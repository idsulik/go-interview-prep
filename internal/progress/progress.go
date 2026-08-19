package progress

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const ExercisesDir = "exercises"

// Levels is the ordered difficulty labels used in reports.
var Levels = []string{"easy", "medium", "hard"}

// Task is one exercise parsed from a source file header.
type Task struct {
	Topic  string
	Number int
	Name   string
	Level  string
	Type   string
	File   string
	Solved bool
	Ran    bool
}

// RunOpts configures a go test invocation.
type RunOpts struct {
	Topic   string
	Run     string
	Race    bool
	Timeout string
	Reveal  bool
}

// TestEvent is the subset of go test -json we surface to callers.
type TestEvent struct {
	Action  string  `json:"Action"`
	Package string  `json:"Package"`
	Test    string  `json:"Test"`
	Output  string  `json:"Output"`
	Elapsed float64 `json:"Elapsed"`
}

// EventHandler receives streamed test events. Nil is allowed.
type EventHandler func(TestEvent)

var (
	taskHeaderRe = regexp.MustCompile(`^// --- Task (\d+): (.+?) -*$`)
	taskMetaRe   = regexp.MustCompile(`^// Level: (easy|medium|hard) \| Type: (implement|fix|predict)$`)
)

// CollectTasks walks exercises/ and parses task headers from every .go file.
func CollectTasks(root, topic string) ([]*Task, error) {
	base := filepath.Join(root, ExercisesDir)
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, err
	}

	var tasks []*Task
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
			found, err := ParseTasks(e.Name(), f)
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

// ParseTasks reads task headers from one exercise file.
func ParseTasks(topic, path string) ([]*Task, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var (
		tasks   []*Task
		pending *Task
	)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), " ")

		if m := taskHeaderRe.FindStringSubmatch(line); m != nil {
			n, err := strconv.Atoi(m[1])
			if err != nil {
				return nil, fmt.Errorf("%s: bad task number %q", path, m[1])
			}
			pending = &Task{Topic: topic, Number: n, Name: strings.TrimSpace(m[2]), File: path}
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

// ParseDescription returns the comment block between the metadata line and the
// first func declaration in a task file.
func ParseDescription(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var (
		afterMeta bool
		lines     []string
	)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if taskMetaRe.MatchString(strings.TrimRight(line, " ")) {
			afterMeta = true
			continue
		}
		if !afterMeta {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "func ") {
			break
		}
		if strings.HasPrefix(trimmed, "//") {
			text := strings.TrimSpace(strings.TrimPrefix(trimmed, "//"))
			lines = append(lines, text)
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}

	return strings.TrimSpace(strings.Join(lines, "\n")), nil
}

// RunTests shells out to go test -json and returns per-topic top-level results.
func RunTests(root string, opts RunOpts, handler EventHandler) (map[string]map[string]bool, error) {
	out, err := runTestCommand(root, opts)
	if err != nil {
		var exitErr *exec.ExitError
		if ok := asExitError(err, &exitErr); !ok || len(out) == 0 {
			return nil, fmt.Errorf("running the tests failed: %w\n%s", err, stderrOf(err))
		}
	}

	return ParseTestOutput(out, handler)
}

// RunTestsStream runs go test -json, streams events through handler, and returns
// parsed top-level pass/fail results. Test failures return a nil error; build
// failures return an error.
func RunTestsStream(root string, opts RunOpts, handler EventHandler) (map[string]map[string]bool, error) {
	cmd, err := newTestCommand(root, opts)
	if err != nil {
		return nil, err
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	results := make(map[string]map[string]bool)
	dec := json.NewDecoder(stdout)
	for dec.More() {
		var r TestEvent
		if err := dec.Decode(&r); err != nil {
			return nil, fmt.Errorf("parsing test output: %w", err)
		}
		recordEvent(results, r)
		if handler != nil {
			handler(r)
		}
	}

	stderrBytes, _ := io.ReadAll(stderr)
	if err := cmd.Wait(); err != nil {
		if len(stderrBytes) > 0 {
			return nil, fmt.Errorf("running the tests failed: %w\n%s", err, string(stderrBytes))
		}
		var exitErr *exec.ExitError
		if asExitError(err, &exitErr) {
			return results, nil
		}
		return results, err
	}
	return results, nil
}

func recordEvent(results map[string]map[string]bool, r TestEvent) {
	if r.Test == "" || strings.Contains(r.Test, "/") {
		return
	}
	switch r.Action {
	case "pass", "fail":
		pkg := topicFromPackage(r.Package)
		if results[pkg] == nil {
			results[pkg] = make(map[string]bool)
		}
		results[pkg][r.Test] = r.Action == "pass"
	}
}

func runTestCommand(root string, opts RunOpts) ([]byte, error) {
	cmd, err := newTestCommand(root, opts)
	if err != nil {
		return nil, err
	}
	return cmd.Output()
}

func newTestCommand(root string, opts RunOpts) (*exec.Cmd, error) {
	pattern := "./" + ExercisesDir + "/..."
	if opts.Topic != "" {
		pattern = "./" + ExercisesDir + "/" + opts.Topic + "/..."
	}

	timeout := opts.Timeout
	if timeout == "" {
		timeout = "600s"
	}

	args := []string{"test", "-json", "-count=1", "-timeout", timeout}
	if opts.Race {
		args = append(args, "-race")
	}
	if opts.Run != "" {
		args = append(args, "-run", opts.Run)
	}
	args = append(args, pattern)

	cmd := exec.Command("go", args...)
	cmd.Dir = root
	if opts.Reveal {
		cmd.Env = append(os.Environ(), "GOPREP_REVEAL=1")
	}
	return cmd, nil
}

// ParseTestOutput decodes go test -json output into pass/fail per top-level test.
func ParseTestOutput(out []byte, handler EventHandler) (map[string]map[string]bool, error) {
	results := make(map[string]map[string]bool)
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for dec.More() {
		var r TestEvent
		if err := dec.Decode(&r); err != nil {
			return nil, fmt.Errorf("parsing test output: %w", err)
		}
		if handler != nil {
			handler(r)
		}
		if r.Test == "" || strings.Contains(r.Test, "/") {
			continue
		}

		switch r.Action {
		case "pass", "fail":
			pkg := topicFromPackage(r.Package)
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

func topicFromPackage(pkg string) string {
	parts := strings.Split(pkg, "/")
	return parts[len(parts)-1]
}

// ApplyResults marks tasks solved when every matching top-level test passed.
func ApplyResults(tasks []*Task, results map[string]map[string]bool) {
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

// Status returns solved, todo, or no test found for a task.
func Status(t *Task) string {
	switch {
	case t.Solved:
		return "solved"
	case !t.Ran:
		return "no test found"
	default:
		return "todo"
	}
}

// FilterTasks returns tasks matching optional query filters.
func FilterTasks(tasks []*Task, topic, level, typ, status string) []*Task {
	var out []*Task
	for _, t := range tasks {
		if topic != "" && t.Topic != topic {
			continue
		}
		if level != "" && t.Level != level {
			continue
		}
		if typ != "" && t.Type != typ {
			continue
		}
		if status != "" && Status(t) != status {
			continue
		}
		out = append(out, t)
	}
	return out
}

// TaskByNumber finds a task in a slice by topic and number.
func TaskByNumber(tasks []*Task, topic string, number int) *Task {
	for _, t := range tasks {
		if t.Topic == topic && t.Number == number {
			return t
		}
	}
	return nil
}
