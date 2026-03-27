package service

import (
	"context"
	"errors"
	"os"

	domainerrors "github.com/KOMKZ/go-yogan-domain-workspace/errors"
	"github.com/KOMKZ/go-yogan-domain-workspace/model"
	"github.com/KOMKZ/go-yogan-domain-workspace/repository"
	"gorm.io/gorm"
)

type WorkspaceService struct {
	repo repository.WorkspaceRepository
}

func NewWorkspaceService(repo repository.WorkspaceRepository) *WorkspaceService {
	return &WorkspaceService{repo: repo}
}

type CreateInput struct {
	Name                string
	Path                string
	AdminID             uint
	EmbeddingProviderID *uint
}

func (s *WorkspaceService) Create(ctx context.Context, in CreateInput) (*model.Workspace, error) {
	info, err := os.Stat(in.Path)
	if err != nil || !info.IsDir() {
		return nil, domainerrors.ErrInvalidWorkspacePath
	}

	existing, err := s.repo.FindByPath(ctx, in.AdminID, in.Path)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, domainerrors.ErrPathAlreadyExists
	}

	ws := &model.Workspace{
		Name:                in.Name,
		Path:                in.Path,
		AdminID:             in.AdminID,
		EmbeddingProviderID: in.EmbeddingProviderID,
		Status:              model.WorkspaceStatusPending,
	}
	if err := s.repo.Create(ctx, ws); err != nil {
		return nil, err
	}
	return ws, nil
}

func (s *WorkspaceService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *WorkspaceService) GetByID(ctx context.Context, id uint) (*model.Workspace, error) {
	ws, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domainerrors.ErrWorkspaceNotFound
		}
		return nil, err
	}
	return ws, nil
}

func (s *WorkspaceService) ListByAdmin(ctx context.Context, adminID uint, filter repository.WorkspaceFilter) ([]*model.Workspace, int64, error) {
	return s.repo.FindByAdminID(ctx, adminID, filter)
}

func (s *WorkspaceService) GetReadyList(ctx context.Context, adminID uint) ([]*model.Workspace, error) {
	return s.repo.FindReadyByAdminID(ctx, adminID)
}

func (s *WorkspaceService) UpdateStatus(ctx context.Context, id uint, status model.WorkspaceStatus, errorMsg string) error {
	return s.repo.UpdateStatus(ctx, id, status, errorMsg)
}

func (s *WorkspaceService) UpdateIndexStats(ctx context.Context, id uint, fileCount, chunkCount int, totalTokens int64) error {
	return s.repo.UpdateIndexStats(ctx, id, fileCount, chunkCount, totalTokens)
}
