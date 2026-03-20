package do

import (
	"testing"

	"github.com/KOMKZ/go-yogan-domain-workspace/repository"
	"github.com/KOMKZ/go-yogan-domain-workspace/service"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

func TestProvideWorkspaceRepository(t *testing.T) {
	injector := do.New()
	do.Provide(injector, func(_ do.Injector) (*gorm.DB, error) {
		return &gorm.DB{}, nil
	})
	do.Provide(injector, ProvideWorkspaceRepository)

	repo, err := do.Invoke[repository.WorkspaceRepository](injector)
	if err != nil {
		t.Fatalf("failed to invoke repository: %v", err)
	}
	if repo == nil {
		t.Error("expected non-nil repository")
	}
}

func TestProvideWorkspaceService(t *testing.T) {
	injector := do.New()
	do.Provide(injector, func(_ do.Injector) (*gorm.DB, error) {
		return &gorm.DB{}, nil
	})
	do.Provide(injector, ProvideWorkspaceRepository)
	do.Provide(injector, ProvideWorkspaceService)

	svc, err := do.Invoke[*service.WorkspaceService](injector)
	if err != nil {
		t.Fatalf("failed to invoke service: %v", err)
	}
	if svc == nil {
		t.Error("expected non-nil service")
	}
}
