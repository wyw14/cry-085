package migration

import (
	"fmt"
	"strings"
)

type RollbackRequest struct {
	PlanID    string
	Operator  string
	Reason    string
	Confirmed bool
}

// CandidateRollbackAllowed reports whether a migration has progressed far
// enough to be a valid rollback target. Only an Applied migration has concrete
// changes to revert; earlier stages (Previewed, Canary) have not yet been
// applied, so rolling them back would silently mark an unapplied migration as
// rolled back.
func CandidateRollbackAllowed(stage Stage) bool {
	return stage == Applied
}

func ValidateRollbackRequest(request RollbackRequest) error {
	if strings.TrimSpace(request.PlanID) == "" || strings.TrimSpace(request.Operator) == "" || strings.TrimSpace(request.Reason) == "" {
		return ErrMigrationState
	}
	if !request.Confirmed {
		return ErrMigrationState
	}
	return nil
}

func RollbackSummary(plan Plan, request RollbackRequest) string {
	return fmt.Sprintf("%s:%s:%s", plan.ID, plan.Stage, strings.TrimSpace(request.Reason))
}

func RequiresRollbackApproval(stage Stage) bool {
	return stage == Applied || stage == Canary
}

func IsTerminal(stage Stage) bool {
	return stage == RolledBack || stage == Applied
}

func StageLabel(stage Stage) string {
	return strings.ReplaceAll(string(stage), "_", " ")
}

func RollbackAuditFields(plan Plan, request RollbackRequest) map[string]string {
	return map[string]string{
		"plan_id": plan.ID,
		"stage":   string(plan.Stage),
		"actor":   request.Operator,
		"reason":  strings.TrimSpace(request.Reason),
	}
}
