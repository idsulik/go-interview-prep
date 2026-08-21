package contextpkg

import (
	"context"
	"testing"
	"time"
)

func Test07_Child(t *testing.T) {
	t.Run("parent cancel stops child", func(t *testing.T) {
		parent, stop := context.WithCancel(context.Background())
		child, stopChild := Child(parent)
		if child == nil || stopChild == nil {
			t.Fatal("Child returned a nil context or a nil cancel func")
		}
		defer stopChild()

		stop()
		runWithTimeout(t, time.Second, "child after parent cancel", func() {
			<-child.Done()
		})
	})

	t.Run("child cancel leaves parent live", func(t *testing.T) {
		parent, stop := context.WithCancel(context.Background())
		defer stop()
		child, stopChild := Child(parent)
		if child == nil || stopChild == nil {
			t.Fatal("Child returned a nil context or a nil cancel func")
		}
		stopChild()

		runWithTimeout(t, time.Second, "child after its own cancel", func() {
			<-child.Done()
		})
		if parent.Err() != nil {
			t.Errorf("cancelling the child cancelled the parent: %v", parent.Err())
		}
	})
}
