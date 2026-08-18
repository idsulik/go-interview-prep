package slices

import "testing"

func Test06_Clone(t *testing.T) {
	original := []int{1, 2, 3}
	clone := Clone(original)

	if !equalInts(clone, original) {
		t.Fatalf("Clone(%v) = %v, want an equal slice", original, clone)
	}

	clone[0] = 99
	if original[0] != 1 {
		t.Errorf("writing to the clone changed the original: original[0] = %d, want 1", original[0])
	}

	original[2] = 42
	if clone[2] != 3 {
		t.Errorf("writing to the original changed the clone: clone[2] = %d, want 3", clone[2])
	}
}

func Test06_CloneDoesNotShareBackingArray(t *testing.T) {
	original := []int{1, 2, 3}
	clone := Clone(original)

	if sharesBackingArray(original, clone) {
		t.Error("the clone shares its backing array with the original; a slice expression does not copy anything")
	}
}

func Test06_CloneEdgeCases(t *testing.T) {
	if got := Clone(nil); got != nil {
		t.Errorf("Clone(nil) = %v, want nil", got)
	}

	got := Clone([]int{})
	if got == nil {
		t.Error("Clone of an empty slice returned nil, want an empty non-nil slice")
	}
	if len(got) != 0 {
		t.Errorf("Clone of an empty slice has len %d, want 0", len(got))
	}
}

func Test06_CloneAppendIsIsolated(t *testing.T) {
	original := make([]int, 3, 10)
	original[0], original[1], original[2] = 1, 2, 3

	clone := Clone(original)
	_ = append(clone, 777)

	if len(original) != 3 || !equalInts(original, []int{1, 2, 3}) {
		t.Errorf("appending to the clone reached through to the original: %v, want [1 2 3]", original)
	}
	if original[:cap(original)][3] == 777 {
		t.Error("the append wrote into the original's spare capacity: the clone is not independent")
	}
}
