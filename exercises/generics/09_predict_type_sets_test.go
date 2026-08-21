package generics

import (
	"testing"

	"goprep/internal/predicttest"
)

func Test09_PredictTypeSets(t *testing.T) {
	got := predicttest.Capture(snippet09)
	if d := predicttest.Diff("Answer09", Answer09, got); d != "" {
		t.Error(d)
	}
}
