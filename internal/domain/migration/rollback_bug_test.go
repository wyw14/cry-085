package migration

import (
	"testing"
	"time"
)

func TestCanaryCannotRollbackBeforeApply(t *testing.T) {
	plan := Plan{ID: "p1", Stage: Canary, Version: 2}
	if err := plan.Rollback(time.Unix(100, 0)); err == nil {
		t.Fatal("canary migration rolled back before apply")
	}
}
