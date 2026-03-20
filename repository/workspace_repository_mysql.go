package repository

import (
	"context"
	"time"

	"github.com/KOMKZ/go-yogan-domain-workspace/model"
	"gorm.io/gorm"
)

type workspaceRepoMySQL struct {
	db *gorm.DB
}

func NewWorkspaceRepository(db *gorm.DB) WorkspaceRepository {
	return &workspaceRepoMySQL{db: db}
}

func (r *workspaceRepoMySQL) Create(ctx context.Context, ws *model.Workspace) error {
	return r.db.WithContext(ctx).Create(ws).Error
}

func (r *workspaceRepoMySQL) Update(ctx context.Context, ws *model.Workspace) error {
	return r.db.WithContext(ctx).Save(ws).Error
}

func (r *workspaceRepoMySQL) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Workspace{}, id).Error
}

func (r *workspaceRepoMySQL) FindByID(ctx context.Context, id uint) (*model.Workspace, error) {
	var ws model.Workspace
	if err := r.db.WithContext(ctx).First(&ws, id).Error; err != nil {
		return nil, err
	}
	return &ws, nil
}

func (r *workspaceRepoMySQL) FindByAdminID(ctx context.Context, adminID uint, filter WorkspaceFilter) ([]*model.Workspace, int64, error) {
	query := r.db.WithContext(ctx).Where("admin_id = ?", adminID)

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Keyword != "" {
		kw := "%" + filter.Keyword + "%"
		query = query.Where("name LIKE ? OR path LIKE ?", kw, kw)
	}

	var total int64
	if err := query.Model(&model.Workspace{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	var items []*model.Workspace
	err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *workspaceRepoMySQL) FindByPath(ctx context.Context, adminID uint, path string) (*model.Workspace, error) {
	var ws model.Workspace
	err := r.db.WithContext(ctx).Where("admin_id = ? AND path = ?", adminID, path).First(&ws).Error
	if err != nil {
		return nil, err
	}
	return &ws, nil
}

func (r *workspaceRepoMySQL) FindReadyByAdminID(ctx context.Context, adminID uint) ([]*model.Workspace, error) {
	var items []*model.Workspace
	err := r.db.WithContext(ctx).
		Where("admin_id = ? AND status = ?", adminID, model.WorkspaceStatusReady).
		Order("name ASC").
		Find(&items).Error
	return items, err
}

func (r *workspaceRepoMySQL) UpdateStatus(ctx context.Context, id uint, status model.WorkspaceStatus, errorMsg string) error {
	updates := map[string]interface{}{
		"status":        status,
		"error_message": errorMsg,
	}
	if status == model.WorkspaceStatusReady {
		now := time.Now()
		updates["indexed_at"] = &now
	}
	return r.db.WithContext(ctx).Model(&model.Workspace{}).Where("id = ?", id).Updates(updates).Error
}

func (r *workspaceRepoMySQL) UpdateIndexStats(ctx context.Context, id uint, fileCount, chunkCount int, totalTokens int64) error {
	return r.db.WithContext(ctx).Model(&model.Workspace{}).Where("id = ?", id).Updates(map[string]interface{}{
		"file_count":   fileCount,
		"chunk_count":  chunkCount,
		"total_tokens": totalTokens,
	}).Error
}
