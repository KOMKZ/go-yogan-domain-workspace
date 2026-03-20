package do

import (
	"github.com/KOMKZ/go-yogan-domain-workspace/repository"
	"github.com/KOMKZ/go-yogan-domain-workspace/service"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

func ProvideWorkspaceRepository(injector do.Injector) (repository.WorkspaceRepository, error) {
	db := do.MustInvoke[*gorm.DB](injector)
	return repository.NewWorkspaceRepository(db), nil
}

func ProvideWorkspaceService(injector do.Injector) (*service.WorkspaceService, error) {
	repo := do.MustInvoke[repository.WorkspaceRepository](injector)
	return service.NewWorkspaceService(repo), nil
}
