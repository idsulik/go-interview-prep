package slices

import "testing"

func Test02_Chunk(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		size int
		want [][]int
	}{
		{"even split", []int{1, 2, 3, 4}, 2, [][]int{{1, 2}, {3, 4}}},
		{"short last chunk", []int{1, 2, 3, 4, 5}, 2, [][]int{{1, 2}, {3, 4}, {5}}},
		{"size larger than input", []int{1, 2}, 5, [][]int{{1, 2}}},
		{"size one", []int{1, 2, 3}, 1, [][]int{{1}, {2}, {3}}},
		{"size zero", []int{1, 2}, 0, nil},
		{"negative size", []int{1, 2}, -1, nil},
		{"empty input", []int{}, 2, nil},
		{"nil input", nil, 2, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Chunk(tc.in, tc.size)
			if len(got) != len(tc.want) {
				t.Fatalf("Chunk(%v, %d) returned %d chunk(s) %v, want %d %v",
					tc.in, tc.size, len(got), got, len(tc.want), tc.want)
			}
			for i := range tc.want {
				if !equalInts(got[i], tc.want[i]) {
					t.Errorf("Chunk(%v, %d) chunk %d = %v, want %v", tc.in, tc.size, i, got[i], tc.want[i])
				}
			}
		})
	}
}

func Test02_ChunkReturnsViewsIntoInput(t *testing.T) {
	in := []int{1, 2, 3, 4, 5}
	got := Chunk(in, 2)
	if len(got) == 0 {
		t.Fatal("Chunk returned no chunks")
	}

	if !sharesBackingArray(in, got[0]) {
		t.Error("chunks must be subslices of s, but the first chunk does not share its backing array")
	}

	for i, c := range got {
		if cap(c) != len(c) {
			t.Errorf("chunk %d has len %d and cap %d: appending to it would overwrite the next chunk", i, len(c), cap(c))
		}
	}
}

func Test02_ChunkAppendDoesNotCorruptNeighbour(t *testing.T) {
	in := []int{1, 2, 3, 4}
	got := Chunk(in, 2)
	if len(got) != 2 {
		t.Fatalf("Chunk returned %d chunk(s), want 2", len(got))
	}

	second := append([]int(nil), got[1]...)
	_ = append(got[0], 999)

	if !equalInts(got[1], second) {
		t.Errorf("after appending to chunk 0, chunk 1 = %v, want %v: the append leaked into the next chunk", got[1], second)
	}
}
