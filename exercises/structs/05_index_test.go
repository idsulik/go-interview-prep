package structs

import (
	"reflect"
	"testing"
)

func Test05_Index(t *testing.T) {
	tests := []struct {
		name  string
		items []Item
		want  map[Item]int
	}{
		{"nil", nil, map[Item]int{}},
		{"empty", []Item{}, map[Item]int{}},
		{"one", []Item{{SKU: "a", N: 1}}, map[Item]int{{SKU: "a", N: 1}: 1}},
		{"dup", []Item{{SKU: "a", N: 1}, {SKU: "a", N: 1}}, map[Item]int{{SKU: "a", N: 1}: 2}},
		{"distinct n", []Item{{SKU: "a", N: 1}, {SKU: "a", N: 2}}, map[Item]int{{SKU: "a", N: 1}: 1, {SKU: "a", N: 2}: 1}},
		{"distinct sku", []Item{{SKU: "a", N: 1}, {SKU: "b", N: 1}}, map[Item]int{{SKU: "a", N: 1}: 1, {SKU: "b", N: 1}: 1}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Index(tc.items)
			if got == nil {
				t.Fatal("Index returned nil, want an empty map")
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Index(%v) = %v, want %v", tc.items, got, tc.want)
			}
		})
	}
}
