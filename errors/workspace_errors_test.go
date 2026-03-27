package errors

import (
	"errors"
	"testing"

	"github.com/KOMKZ/go-yogan-framework/errcode"
)

func TestWorkspaceErrorsAreLayered(t *testing.T) {
	for _, err := range []error{
		ErrNotAuthenticated,
		ErrWorkspaceNotFound,
		ErrWorkspaceIsIndexing,
		ErrPathAlreadyExists,
		ErrInvalidWorkspacePath,
		ErrEmbeddingProviderUnsupported,
	} {
		var le *errcode.LayeredError
		if !errors.As(err, &le) {
			t.Errorf("expected *errcode.LayeredError, got %T", err)
			continue
		}
		if le.Message() == "" {
			t.Errorf("empty message for %v", err)
		}
	}
}

func TestErrorsAreDistinct(t *testing.T) {
	allErrors := []error{
		ErrNotAuthenticated,
		ErrWorkspaceNotFound,
		ErrWorkspaceIsIndexing,
		ErrPathAlreadyExists,
		ErrInvalidWorkspacePath,
		ErrEmbeddingProviderUnsupported,
	}
	for i, a := range allErrors {
		for j, b := range allErrors {
			if i != j && errors.Is(a, b) {
				t.Errorf("error %d and %d should not match errors.Is", i, j)
			}
		}
	}
}
