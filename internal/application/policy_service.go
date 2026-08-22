package application

import (
	"context"
	"github.com/wyw14/cry-085/internal/domain/workflow"
)

type PolicyService struct{}

func (PolicyService) Preflight(ctx context.Context, template workflow.Template, commit workflow.Commit) (workflow.PolicyResult, error) {
	select {
	case <-ctx.Done():
		return workflow.PolicyResult{}, ctx.Err()
	default:
	}
	if err := template.Validate(); err != nil {
		return workflow.PolicyResult{}, err
	}
	return workflow.CheckCommit(commit, template.CommitRules), nil
}
