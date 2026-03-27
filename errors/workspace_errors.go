package errors

import (
	"net/http"

	"github.com/KOMKZ/go-yogan-framework/errcode"
)

const ModuleWorkspace = 55

var (
	ErrNotAuthenticated = errcode.Register(errcode.New(
		ModuleWorkspace, 3100, "workspace",
		"error.workspace.not_authenticated", "未认证",
		http.StatusUnauthorized,
	))
	ErrWorkspaceNotFound = errcode.Register(errcode.New(
		ModuleWorkspace, 3101, "workspace",
		"error.workspace.not_found", "Workspace 不存在",
		http.StatusNotFound,
	))
	ErrWorkspaceIsIndexing = errcode.Register(errcode.New(
		ModuleWorkspace, 3102, "workspace",
		"error.workspace.indexing", "Workspace 正在索引中",
		http.StatusConflict,
	))
	ErrPathAlreadyExists = errcode.Register(errcode.New(
		ModuleWorkspace, 3103, "workspace",
		"error.workspace.path_exists", "工作区路径已注册",
		http.StatusConflict,
	))
	ErrInvalidWorkspacePath = errcode.Register(errcode.New(
		ModuleWorkspace, 3104, "workspace",
		"error.workspace.invalid_path", "工作区路径不存在或不是目录",
		http.StatusBadRequest,
	))
	ErrEmbeddingProviderUnsupported = errcode.Register(errcode.New(
		ModuleWorkspace, 3105, "workspace",
		"error.workspace.embedding_unsupported", "该 Provider 类型不支持 Embedding",
		http.StatusBadRequest,
	))
)
