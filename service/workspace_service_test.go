package service

import (
	"context"
	"errors"
	"os"
	"testing"

	domainerrors "github.com/KOMKZ/go-yogan-domain-workspace/errors"
	"github.com/KOMKZ/go-yogan-domain-workspace/model"
	"github.com/KOMKZ/go-yogan-domain-workspace/repository"
	"gorm.io/gorm"
)

type mockRepo struct {
	workspaces map[uint]*model.Workspace
	nextID     uint
	byPath     map[string]*model.Workspace
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		workspaces: make(map[uint]*model.Workspace),
		nextID:     1,
		byPath:     make(map[string]*model.Workspace),
	}
}

func (m *mockRepo) Create(_ context.Context, ws *model.Workspace) error {
	ws.ID = m.nextID
	m.nextID++
	m.workspaces[ws.ID] = ws
	key := pathKey(ws.AdminID, ws.Path)
	m.byPath[key] = ws
	return nil
}

func (m *mockRepo) Update(_ context.Context, ws *model.Workspace) error {
	m.workspaces[ws.ID] = ws
	return nil
}

func (m *mockRepo) Delete(_ context.Context, id uint) error {
	delete(m.workspaces, id)
	return nil
}

func (m *mockRepo) FindByID(_ context.Context, id uint) (*model.Workspace, error) {
	ws, ok := m.workspaces[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return ws, nil
}

func (m *mockRepo) FindByAdminID(_ context.Context, adminID uint, filter repository.WorkspaceFilter) ([]*model.Workspace, int64, error) {
	var result []*model.Workspace
	for _, ws := range m.workspaces {
		if ws.AdminID == adminID {
			result = append(result, ws)
		}
	}
	return result, int64(len(result)), nil
}

func (m *mockRepo) FindByPath(_ context.Context, adminID uint, path string) (*model.Workspace, error) {
	key := pathKey(adminID, path)
	ws, ok := m.byPath[key]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return ws, nil
}

func (m *mockRepo) FindReadyByAdminID(_ context.Context, adminID uint) ([]*model.Workspace, error) {
	var result []*model.Workspace
	for _, ws := range m.workspaces {
		if ws.AdminID == adminID && ws.Status == model.WorkspaceStatusReady {
			result = append(result, ws)
		}
	}
	return result, nil
}

func (m *mockRepo) UpdateStatus(_ context.Context, id uint, status model.WorkspaceStatus, errorMsg string) error {
	ws, ok := m.workspaces[id]
	if !ok {
		return gorm.ErrRecordNotFound
	}
	ws.Status = status
	ws.ErrorMessage = errorMsg
	return nil
}

func (m *mockRepo) UpdateIndexStats(_ context.Context, id uint, fileCount, chunkCount int, totalTokens int64) error {
	ws, ok := m.workspaces[id]
	if !ok {
		return gorm.ErrRecordNotFound
	}
	ws.FileCount = fileCount
	ws.ChunkCount = chunkCount
	ws.TotalTokens = totalTokens
	return nil
}

func pathKey(adminID uint, path string) string {
	return string(rune(adminID)) + ":" + path
}

func TestCreateWorkspace(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	tmpDir := t.TempDir()

	ws, err := svc.Create(ctx, CreateInput{
		Name:    "test-ws",
		Path:    tmpDir,
		AdminID: 1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ws.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if ws.Name != "test-ws" {
		t.Errorf("expected name 'test-ws', got %q", ws.Name)
	}
	if ws.Status != model.WorkspaceStatusPending {
		t.Errorf("expected status 'pending', got %q", ws.Status)
	}
}

func TestCreateWorkspaceInvalidPath(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	_, err := svc.Create(ctx, CreateInput{
		Name:    "bad",
		Path:    "/nonexistent/path/abc123xyz",
		AdminID: 1,
	})
	if !errors.Is(err, domainerrors.ErrInvalidWorkspacePath) {
		t.Errorf("expected ErrInvalidWorkspacePath, got %v", err)
	}
}

func TestCreateWorkspaceDuplicatePath(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	tmpDir := t.TempDir()

	_, err := svc.Create(ctx, CreateInput{Name: "ws1", Path: tmpDir, AdminID: 1})
	if err != nil {
		t.Fatalf("first create: %v", err)
	}

	_, err = svc.Create(ctx, CreateInput{Name: "ws2", Path: tmpDir, AdminID: 1})
	if !errors.Is(err, domainerrors.ErrPathAlreadyExists) {
		t.Errorf("expected ErrPathAlreadyExists, got %v", err)
	}
}

func TestCreateWorkspacePathIsFile(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	f, err := os.CreateTemp("", "ws-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.Close()

	_, err = svc.Create(ctx, CreateInput{Name: "file-ws", Path: f.Name(), AdminID: 1})
	if !errors.Is(err, domainerrors.ErrInvalidWorkspacePath) {
		t.Errorf("expected ErrInvalidWorkspacePath for file path, got %v", err)
	}
}

func TestGetByID(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	tmpDir := t.TempDir()
	created, _ := svc.Create(ctx, CreateInput{Name: "ws", Path: tmpDir, AdminID: 1})

	got, err := svc.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "ws" {
		t.Errorf("expected name 'ws', got %q", got.Name)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	_, err := svc.GetByID(ctx, 999)
	if !errors.Is(err, domainerrors.ErrWorkspaceNotFound) {
		t.Errorf("expected ErrWorkspaceNotFound, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	tmpDir := t.TempDir()
	created, _ := svc.Create(ctx, CreateInput{Name: "ws", Path: tmpDir, AdminID: 1})

	err := svc.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = svc.GetByID(ctx, created.ID)
	if !errors.Is(err, domainerrors.ErrWorkspaceNotFound) {
		t.Errorf("expected not found after delete, got %v", err)
	}
}

func TestListByAdmin(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		tmpDir := t.TempDir()
		_, _ = svc.Create(ctx, CreateInput{Name: "ws", Path: tmpDir, AdminID: 1})
	}
	tmpDir := t.TempDir()
	_, _ = svc.Create(ctx, CreateInput{Name: "other", Path: tmpDir, AdminID: 2})

	items, total, err := svc.ListByAdmin(ctx, 1, repository.WorkspaceFilter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 3 {
		t.Errorf("expected total 3, got %d", total)
	}
	if len(items) != 3 {
		t.Errorf("expected 3 items, got %d", len(items))
	}
}

func TestGetReadyList(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	tmpDir1 := t.TempDir()
	ws1, _ := svc.Create(ctx, CreateInput{Name: "ready", Path: tmpDir1, AdminID: 1})
	_ = svc.UpdateStatus(ctx, ws1.ID, model.WorkspaceStatusReady, "")

	tmpDir2 := t.TempDir()
	_, _ = svc.Create(ctx, CreateInput{Name: "pending", Path: tmpDir2, AdminID: 1})

	ready, err := svc.GetReadyList(ctx, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ready) != 1 {
		t.Errorf("expected 1 ready workspace, got %d", len(ready))
	}
}

func TestUpdateStatus(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	tmpDir := t.TempDir()
	ws, _ := svc.Create(ctx, CreateInput{Name: "ws", Path: tmpDir, AdminID: 1})

	err := svc.UpdateStatus(ctx, ws.ID, model.WorkspaceStatusIndexing, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, _ := svc.GetByID(ctx, ws.ID)
	if got.Status != model.WorkspaceStatusIndexing {
		t.Errorf("expected status 'indexing', got %q", got.Status)
	}
}

func TestCreateWorkspaceRepoFindByPathError(t *testing.T) {
	repo := &errorOnFindByPathRepo{mockRepo: newMockRepo()}
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	tmpDir := t.TempDir()
	_, err := svc.Create(ctx, CreateInput{Name: "ws", Path: tmpDir, AdminID: 1})
	if err == nil || err.Error() != "db connection lost" {
		t.Errorf("expected 'db connection lost' error, got %v", err)
	}
}

type errorOnFindByPathRepo struct {
	*mockRepo
}

func (e *errorOnFindByPathRepo) FindByPath(_ context.Context, _ uint, _ string) (*model.Workspace, error) {
	return nil, errors.New("db connection lost")
}

func TestGetByIDUnexpectedError(t *testing.T) {
	repo := &errorOnFindByIDRepo{mockRepo: newMockRepo()}
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	_, err := svc.GetByID(ctx, 1)
	if err == nil || err.Error() != "unexpected db error" {
		t.Errorf("expected 'unexpected db error', got %v", err)
	}
}

type errorOnFindByIDRepo struct {
	*mockRepo
}

func (e *errorOnFindByIDRepo) FindByID(_ context.Context, _ uint) (*model.Workspace, error) {
	return nil, errors.New("unexpected db error")
}

func TestCreateWorkspaceRepoCreateError(t *testing.T) {
	repo := &errorOnCreateRepo{mockRepo: newMockRepo()}
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	tmpDir := t.TempDir()
	_, err := svc.Create(ctx, CreateInput{Name: "ws", Path: tmpDir, AdminID: 1})
	if err == nil || err.Error() != "insert failed" {
		t.Errorf("expected 'insert failed', got %v", err)
	}
}

type errorOnCreateRepo struct {
	*mockRepo
}

func (e *errorOnCreateRepo) Create(_ context.Context, _ *model.Workspace) error {
	return errors.New("insert failed")
}

func TestUpdateIndexStats(t *testing.T) {
	repo := newMockRepo()
	svc := NewWorkspaceService(repo)
	ctx := context.Background()

	tmpDir := t.TempDir()
	ws, _ := svc.Create(ctx, CreateInput{Name: "ws", Path: tmpDir, AdminID: 1})

	err := svc.UpdateIndexStats(ctx, ws.ID, 100, 500, 25000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, _ := svc.GetByID(ctx, ws.ID)
	if got.FileCount != 100 {
		t.Errorf("expected file_count 100, got %d", got.FileCount)
	}
	if got.ChunkCount != 500 {
		t.Errorf("expected chunk_count 500, got %d", got.ChunkCount)
	}
	if got.TotalTokens != 25000 {
		t.Errorf("expected total_tokens 25000, got %d", got.TotalTokens)
	}
}
