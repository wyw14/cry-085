package repository

import (
	"errors"
	"strings"

	"github.com/wyw14/cry-085/internal/domain/workflow"
)

type TransitionDecision struct {
	Allowed bool
	State   workflow.BranchState
	Err     error
}

// EvaluateTransition centralizes branch policy decisions so future templates
// can add approvals, freeze windows, or actor-specific checks without putting
// those rules in transport handlers.
func EvaluateTransition(current workflow.BranchState, action string, protected bool) TransitionDecision {
	decision := TransitionDecision{State: current}
	if strings.TrimSpace(action) == "" {
		decision.Err = errors.New("branch action is required")
		return decision
	}
	if !workflow.ValidBranchState(current) {
		decision.Err = errors.New("branch state is invalid")
		return decision
	}
	// Protected branches cannot be advanced by a direct write; the state
	// machine rejects that transition so template protection is enforced
	// uniformly rather than bypassed at the policy layer.
	next, err := workflow.NextBranchState(current, action, protected)
	if err != nil {
		decision.Err = err
		return decision
	}
	decision.Allowed = true
	decision.State = next
	return decision
}
