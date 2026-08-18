package syncprim

import (
	"testing"

	"goprep/internal/predicttest"
)

func Test09_PredictAtomics(t *testing.T) {
	got := predicttest.Capture(snippet09)
	if d := predicttest.Diff("Answer09", Answer09, got); d != "" {
		t.Error(d)
	}
}
