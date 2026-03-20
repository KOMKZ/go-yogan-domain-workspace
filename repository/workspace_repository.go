package repository

import (
	"context"

	"github.com/KOMKZ/go-yogan-domain-workspace/model"
)

type WorkspaceRepository interface {
	Create(ctx context.Context, ws *model.Workspace) error
	Update(ctx context.Context, ws *model.Workspace) error
	Delete(ctx context.Context, id uint) error
	FindByID(ctx context.Context, id uint) (*model.Workspace, error)
	FindByAdminID(ctx context.Context, adminID uint, filter WorkspaceFilter) ([]*model.Workspace, int64, error)
	FindByPath(ctx context.Context, adminID uint, path string) (*model.Workspace, error)
	FindReadyByAdminID(ctx context.Context, adminID uint) ([]*model.Workspace, error)
	UpdateStatus(ctx context.Context, id uint, status model.WorkspaceStatus, errorMsg string) error
	UpdateIndexStats(ctx context.Context, id uint, fileCount, chunkCount int, totalTokens int64) error
}

type WorkspaceFilter struct {
	Status   string
	Keyword  string
	Page     int
	PageSize int
}
