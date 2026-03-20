package repository

import (
	"testing"
)

func TestWorkspaceFilterDefaults(t *testing.T) {
	f := WorkspaceFilter{}
	if f.Page != 0 {
		t.Errorf("expected default Page 0, got %d", f.Page)
	}
	if f.PageSize != 0 {
		t.Errorf("expected default PageSize 0, got %d", f.PageSize)
	}
	if f.Status != "" {
		t.Errorf("expected empty Status, got %q", f.Status)
	}
	if f.Keyword != "" {
		t.Errorf("expected empty Keyword, got %q", f.Keyword)
	}
}
