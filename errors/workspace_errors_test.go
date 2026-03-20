package errors

import (
	"errors"
	"testing"
)

func TestErrorMessages(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{ErrWorkspaceNotFound, "workspace not found"},
		{ErrWorkspaceIsIndexing, "workspace is currently indexing"},
		{ErrPathAlreadyExists, "workspace path already registered"},
		{ErrInvalidWorkspacePath, "workspace path does not exist or is not a directory"},
	}
	for _, tt := range tests {
		if tt.err.Error() != tt.want {
			t.Errorf("error message = %q, want %q", tt.err.Error(), tt.want)
		}
	}
}

func TestErrorsAreDistinct(t *testing.T) {
	allErrors := []error{ErrWorkspaceNotFound, ErrWorkspaceIsIndexing, ErrPathAlreadyExists, ErrInvalidWorkspacePath}
	for i, a := range allErrors {
		for j, b := range allErrors {
			if i != j && errors.Is(a, b) {
				t.Errorf("error %d and %d should not be equal", i, j)
			}
		}
	}
}
