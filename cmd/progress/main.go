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
	"flag"
	"fmt"
	"os"

	"goprep/internal/progress"
	"goprep/internal/workspace"
)

func main() {
	verbose := flag.Bool("v", false, "list every task and its status")
	topic := flag.String("topic", "", "limit the report to one topic")
	flag.Parse()

	root, err := workspace.RepoRoot()
	if err != nil {
		fail(err)
	}

	tasks, err := progress.CollectTasks(root, *topic)
	if err != nil {
		fail(err)
	}
	if len(tasks) == 0 {
		if *topic != "" {
			fail(fmt.Errorf("no tasks found for topic %q", *topic))
		}
		fail(fmt.Errorf("no tasks found under %s", progress.ExercisesDir))
	}

	results, err := progress.RunTests(root, progress.RunOpts{Topic: *topic}, nil)
	if err != nil {
		fail(err)
	}
	progress.ApplyResults(tasks, results)

	progress.Report(os.Stdout, tasks, *verbose)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "progress:", err)
	os.Exit(1)
}
