package application

import (
	"context"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
	"testing"
	"time"
)

func services() *WorkflowService {
	store := memory.New()
	store.Seed()
	return &WorkflowService{Store: store, Clock: platform.FixedClock{Value: time.Unix(100, 0)}, IDs: &platform.SequenceIDs{Prefix: "test"}}
}
func TestBranchWorkflowCrossLayer(t *testing.T) {
	s := services()
	b, err := s.CreateBranch(context.Background(), "user-reviewer", "repo-demo", "tpl-github", "feature/approval", "main")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.TransitionBranch(context.Background(), "user-reviewer", b.ID, "validate", 1); err != nil {
		t.Fatal(err)
	}
	if s.ExplainBranch(b.ID) == "" {
		t.Fatal("missing explanation")
	}
}
func TestBranchVersionPreventsOverwrite(t *testing.T) {
	s := services()
	b, err := s.CreateBranch(context.Background(), "user-reviewer", "repo-demo", "tpl-github", "feature/race", "main")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.TransitionBranch(context.Background(), "user-reviewer", b.ID, "validate", 99); err != ErrConflict {
		t.Fatalf("got %v", err)
	}
}
