package errors

import "errors"

var (
	ErrWorkspaceNotFound    = errors.New("workspace not found")
	ErrWorkspaceIsIndexing  = errors.New("workspace is currently indexing")
	ErrPathAlreadyExists    = errors.New("workspace path already registered")
	ErrInvalidWorkspacePath = errors.New("workspace path does not exist or is not a directory")
)
