package contextpkg

import (
	"context"
	"testing"
)

type testKey struct{}

func Test03_StringValue(t *testing.T) {
	ctx := context.WithValue(context.Background(), testKey{}, "ada")

	t.Run("present", func(t *testing.T) {
		got, ok := StringValue(ctx, testKey{})
		if got != "ada" || !ok {
			t.Errorf("StringValue(present) = %q, %v, want %q, true", got, ok, "ada")
		}
	})

	t.Run("missing", func(t *testing.T) {
		got, ok := StringValue(context.Background(), testKey{})
		if got != "" || ok {
			t.Errorf("StringValue(missing) = %q, %v, want \"\", false", got, ok)
		}
	})

	t.Run("wrong type", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), testKey{}, 7)
		got, ok := StringValue(ctx, testKey{})
		if got != "" || ok {
			t.Errorf("StringValue(int) = %q, %v, want \"\", false", got, ok)
		}
	})

	t.Run("empty string is present", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), testKey{}, "")
		got, ok := StringValue(ctx, testKey{})
		if got != "" || !ok {
			t.Errorf("StringValue(empty string) = %q, %v, want \"\", true", got, ok)
		}
	})
}
