package model

import (
	"testing"
)

func TestWorkspaceTableName(t *testing.T) {
	ws := Workspace{}
	if ws.TableName() != "workspaces" {
		t.Errorf("expected table name 'workspaces', got '%s'", ws.TableName())
	}
}

func TestWorkspaceIsReady(t *testing.T) {
	tests := []struct {
		status WorkspaceStatus
		want   bool
	}{
		{WorkspaceStatusReady, true},
		{WorkspaceStatusPending, false},
		{WorkspaceStatusIndexing, false},
		{WorkspaceStatusError, false},
		{WorkspaceStatusStale, false},
	}
	for _, tt := range tests {
		ws := &Workspace{Status: tt.status}
		if got := ws.IsReady(); got != tt.want {
			t.Errorf("IsReady() with status %q = %v, want %v", tt.status, got, tt.want)
		}
	}
}

func TestWorkspaceIsIndexing(t *testing.T) {
	tests := []struct {
		status WorkspaceStatus
		want   bool
	}{
		{WorkspaceStatusIndexing, true},
		{WorkspaceStatusReady, false},
		{WorkspaceStatusPending, false},
	}
	for _, tt := range tests {
		ws := &Workspace{Status: tt.status}
		if got := ws.IsIndexing(); got != tt.want {
			t.Errorf("IsIndexing() with status %q = %v, want %v", tt.status, got, tt.want)
		}
	}
}

func TestWorkspaceStatusConstants(t *testing.T) {
	expected := map[WorkspaceStatus]string{
		WorkspaceStatusPending:  "pending",
		WorkspaceStatusIndexing: "indexing",
		WorkspaceStatusReady:    "ready",
		WorkspaceStatusError:    "error",
		WorkspaceStatusStale:    "stale",
	}
	for status, want := range expected {
		if string(status) != want {
			t.Errorf("status constant %v = %q, want %q", status, string(status), want)
		}
	}
}
