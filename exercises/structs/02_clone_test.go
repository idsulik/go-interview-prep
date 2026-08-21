package structs

import (
	"reflect"
	"testing"
)

func Test02_Clone(t *testing.T) {
	t.Run("content", func(t *testing.T) {
		p := Profile{Name: "ann", Tags: []string{"a", "b"}}
		got := Clone(p)
		if got.Name != p.Name {
			t.Errorf("Clone().Name = %q, want %q", got.Name, p.Name)
		}
		if !reflect.DeepEqual(got.Tags, p.Tags) {
			t.Errorf("Clone().Tags = %v, want %v", got.Tags, p.Tags)
		}
	})

	t.Run("index write", func(t *testing.T) {
		p := Profile{Name: "ann", Tags: []string{"a", "b"}}
		got := Clone(p)
		if got.Tags == nil || len(got.Tags) < 1 {
			t.Fatal("Clone().Tags is empty, want a copy of the original tags")
		}
		got.Tags[0] = "z"
		if p.Tags[0] == "z" {
			t.Error("writing Clone().Tags[0] changed the original")
		}
		if sameBacking(got.Tags, p.Tags) {
			t.Error("clone and original share the same Tags slice")
		}
	})

	t.Run("append spare cap", func(t *testing.T) {
		tags := make([]string, 1, 4)
		tags[0] = "a"
		p := Profile{Tags: tags}
		got := Clone(p)
		if got.Tags == nil {
			t.Fatal("Clone().Tags is nil, want a copy")
		}
		got.Tags = append(got.Tags, "b")
		if len(p.Tags) != 1 {
			t.Errorf("append on the clone grew the original to len %d, want 1", len(p.Tags))
		}
	})

	t.Run("nil tags", func(t *testing.T) {
		got := Clone(Profile{Name: "ann"})
		if got.Name != "ann" {
			t.Errorf("Clone().Name = %q, want %q", got.Name, "ann")
		}
		if got.Tags != nil {
			t.Errorf("Clone().Tags = %v, want nil", got.Tags)
		}
	})
}
