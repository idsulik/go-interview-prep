package errors

import (
	stderrors "errors"
	"fmt"
)

// Shared test helpers for this topic. Nothing here reveals a solution.

func wrap(msg string, err error) error {
	return fmt.Errorf("%s: %w", msg, err)
}

func newSentinel(text string) error {
	return stderrors.New(text)
}
