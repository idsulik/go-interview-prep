package concurrency

import (
	"testing"

	"goprep/internal/predicttest"
)

func Test08_PredictHandoff(t *testing.T) {
	got := predicttest.Capture(snippet08)
	if d := predicttest.Diff("Answer08", Answer08, got); d != "" {
		t.Error(d)
	}
}
