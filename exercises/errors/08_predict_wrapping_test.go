package errors

import (
	"testing"

	"goprep/internal/predicttest"
)

func Test08_PredictWrapping(t *testing.T) {
	got := predicttest.Capture(snippet08)
	if d := predicttest.Diff("Answer08", Answer08, got); d != "" {
		t.Error(d)
	}
}
