package concurrency

import (
	"testing"

	"goprep/internal/predicttest"
)

func Test16_PredictNilSelect(t *testing.T) {
	got := predicttest.Capture(snippet16)
	if d := predicttest.Diff("Answer16", Answer16, got); d != "" {
		t.Error(d)
	}
}
