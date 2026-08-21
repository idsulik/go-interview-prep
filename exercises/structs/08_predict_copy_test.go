package structs

import (
	"testing"

	"goprep/internal/predicttest"
)

func Test08_PredictCopy(t *testing.T) {
	got := predicttest.Capture(snippet08)
	if d := predicttest.Diff("Answer08", Answer08, got); d != "" {
		t.Error(d)
	}
}
