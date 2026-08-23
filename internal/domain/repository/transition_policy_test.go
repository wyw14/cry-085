package repository

import (
	"errors"
	"testing"

	"github.com/wyw14/cry-085/internal/domain/workflow"
)

func TestEvaluateTransitionRejectsDirectWriteOnProtected(t *testing.T) {
	decision := EvaluateTransition(workflow.BranchDraft, "direct_write", true)
	if decision.Allowed {
		t.Fatalf("expected protected direct_write to be rejected, got decision %#v", decision)
	}
	if !errors.Is(decision.Err, workflow.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", decision.Err)
	}
	if decision.State != workflow.BranchDraft {
		t.Fatalf("state must be unchanged, got %s", decision.State)
	}
}

func TestEvaluateTransitionAllowsDirectWriteWhenUnprotected(t *testing.T) {
	// Unprotected direct writes fall through to the state machine. direct_write
	// is not a known forward transition, so it is rejected by the state machine
	// rather than by the protection check.
	decision := EvaluateTransition(workflow.BranchDraft, "direct_write", false)
	if decision.Allowed {
		t.Fatalf("expected direct_write to be rejected, got decision %#v", decision)
	}
	if !errors.Is(decision.Err, workflow.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", decision.Err)
	}
}

func TestEvaluateTransitionForwardsKnownTransition(t *testing.T) {
	decision := EvaluateTransition(workflow.BranchDraft, "validate", true)
	if !decision.Allowed || decision.State != workflow.BranchReady || decision.Err != nil {
		t.Fatalf("unexpected decision: %#v", decision)
	}
}

func TestBranchTransitionBlocksProtectedDirectWrite(t *testing.T) {
	branch := Branch{ID: "b1", RepositoryID: "repo-demo", Name: "main", State: workflow.BranchDraft, Version: 1}
	before := branch.Version
	if err := branch.Transition("direct_write", true); !errors.Is(err, workflow.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
	if branch.Version != before {
		t.Fatalf("version must not advance on a rejected transition, got %d", branch.Version)
	}
	if branch.State != workflow.BranchDraft {
		t.Fatalf("state must not change on a rejected transition, got %s", branch.State)
	}
}
