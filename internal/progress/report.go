package progress

import (
	"fmt"
	"io"
	"strings"
)

// TopicSummary aggregates solved counts for one topic.
type TopicSummary struct {
	Topic  string                `json:"topic"`
	Solved int                   `json:"solved"`
	Total  int                   `json:"total"`
	Levels map[string]LevelCount `json:"levels"`
}

// LevelCount holds solved/total for one difficulty.
type LevelCount struct {
	Solved int `json:"solved"`
	Total  int `json:"total"`
}

// Summarize builds per-topic and total progress summaries.
func Summarize(tasks []*Task) ([]TopicSummary, TopicSummary) {
	byTopic := make(map[string][]*Task)
	var topics []string
	for _, t := range tasks {
		if _, ok := byTopic[t.Topic]; !ok {
			topics = append(topics, t.Topic)
		}
		byTopic[t.Topic] = append(byTopic[t.Topic], t)
	}

	var summaries []TopicSummary
	for _, topic := range topics {
		summaries = append(summaries, summarizeGroup(topic, byTopic[topic]))
	}

	return summaries, summarizeGroup("TOTAL", tasks)
}

func summarizeGroup(name string, tasks []*Task) TopicSummary {
	levels := make(map[string]LevelCount)
	for _, l := range Levels {
		var group []*Task
		for _, t := range tasks {
			if t.Level == l {
				group = append(group, t)
			}
		}
		solved := 0
		for _, t := range group {
			if t.Solved {
				solved++
			}
		}
		levels[l] = LevelCount{Solved: solved, Total: len(group)}
	}

	solved := 0
	for _, t := range tasks {
		if t.Solved {
			solved++
		}
	}

	return TopicSummary{
		Topic:  name,
		Solved: solved,
		Total:  len(tasks),
		Levels: levels,
	}
}

// Report prints the CLI progress table.
func Report(w io.Writer, tasks []*Task, verbose bool) {
	topics := make([]string, 0)
	byTopic := make(map[string][]*Task)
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
				fmt.Sprintf("%02d", t.Number), t.Name, t.Level, t.Type, Status(t))
		}
	}

	fmt.Fprintln(w, strings.Repeat("-", 62))
	fmt.Fprintf(w, "%-14s %8s  %s\n", "TOTAL", ratio(tasks), levelColumns(tasks))

	if !verbose {
		fmt.Fprintln(w, "\nRun with -v to list every task: go run ./cmd/progress -v")
	}
}

func header() string {
	cols := make([]string, 0, len(Levels))
	for _, l := range Levels {
		cols = append(cols, fmt.Sprintf("%9s", strings.ToUpper(l)))
	}
	return strings.Join(cols, " ")
}

func levelColumns(tasks []*Task) string {
	cols := make([]string, 0, len(Levels))
	for _, l := range Levels {
		var group []*Task
		for _, t := range tasks {
			if t.Level == l {
				group = append(group, t)
			}
		}
		cols = append(cols, fmt.Sprintf("%9s", ratio(group)))
	}
	return strings.Join(cols, " ")
}

func ratio(tasks []*Task) string {
	solved := 0
	for _, t := range tasks {
		if t.Solved {
			solved++
		}
	}
	return fmt.Sprintf("%d/%d", solved, len(tasks))
}
