package maps

import (
	"testing"

	"goprep/internal/predicttest"
)

func Test09_PredictIterationOrder(t *testing.T) {
	got := predicttest.Capture(snippet09)
	if d := predicttest.DiffUnordered("Answer09", Answer09, got); d != "" {
		t.Error(d)
	}
}
