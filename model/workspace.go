package model

import "time"

type WorkspaceStatus string

const (
	WorkspaceStatusPending  WorkspaceStatus = "pending"
	WorkspaceStatusIndexing WorkspaceStatus = "indexing"
	WorkspaceStatusReady    WorkspaceStatus = "ready"
	WorkspaceStatusError    WorkspaceStatus = "error"
	WorkspaceStatusStale    WorkspaceStatus = "stale"
)

type Workspace struct {
	ID                  uint            `gorm:"primarykey" json:"id"`
	Name                string          `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Path                string          `gorm:"column:path;type:varchar(512);not null" json:"path"`
	AdminID             uint            `gorm:"column:admin_id;not null;index" json:"admin_id"`
	EmbeddingProviderID *uint           `gorm:"column:embedding_provider_id" json:"embedding_provider_id"`
	Status              WorkspaceStatus `gorm:"column:status;type:varchar(16);not null;default:pending;index" json:"status"`
	IndexedAt           *time.Time      `gorm:"column:indexed_at" json:"indexed_at"`
	ChunkCount          int             `gorm:"column:chunk_count;not null;default:0" json:"chunk_count"`
	FileCount           int             `gorm:"column:file_count;not null;default:0" json:"file_count"`
	TotalTokens         int64           `gorm:"column:total_tokens;not null;default:0" json:"total_tokens"`
	EmbeddingProvider   string          `gorm:"column:embedding_provider;type:varchar(64);not null;default:''" json:"embedding_provider"`
	VectorStoreType     string          `gorm:"column:vector_store_type;type:varchar(32);not null;default:inmemory" json:"vector_store_type"`
	ErrorMessage        string          `gorm:"column:error_message;type:text" json:"error_message,omitempty"`
	CreatedAt           time.Time       `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time       `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Workspace) TableName() string {
	return "workspaces"
}

func (w *Workspace) IsReady() bool {
	return w.Status == WorkspaceStatusReady
}

func (w *Workspace) IsIndexing() bool {
	return w.Status == WorkspaceStatusIndexing
}
