package repository

import (
	"testing"

	"github.com/wyw14/cry-085/internal/domain/workflow"
)

func TestProtectedBranchRejectsDirectWrite(t *testing.T) {
	branch := Branch{ID: "b1", RepositoryID: "repo-demo", Name: "feature/a", State: workflow.BranchDraft, Version: 1}
	if err := branch.Transition("direct_write", true); err == nil {
		t.Fatal("protected branch accepted direct write")
	}
}
