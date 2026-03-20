# go-yogan-domain-workspace

Workspace 领域包 — 管理代码工作区的注册、索引状态与检索统计。

## For Humans

- 注册本地代码目录为工作区
- 跟踪索引状态（pending → indexing → ready / error / stale）
- 记录索引统计（文件数、代码块数、Token 数）
- 按管理员查询工作区列表、筛选就绪工作区

## For AI Agents

- **Entity**: `model.Workspace` — 工作区实体，含状态枚举 `WorkspaceStatus`
- **Repository**: `repository.WorkspaceRepository` — CRUD + `FindByAdminID` + `FindByPath` + `FindReadyByAdminID` + `UpdateStatus` + `UpdateIndexStats`
- **Service**: `service.WorkspaceService` — `Create` / `Delete` / `GetByID` / `ListByAdmin` / `GetReadyList` / `UpdateStatus` / `UpdateIndexStats`
- **Provider**: `provider/do.ProvideWorkspaceRepository`, `provider/do.ProvideWorkspaceService`
- **Errors**: `errors.ErrWorkspaceNotFound`, `errors.ErrWorkspaceIsIndexing`, `errors.ErrPathAlreadyExists`, `errors.ErrInvalidWorkspacePath`
