package exception

import (
	"testing"
	"time"
)

func TestExpiredExceptionIsInactive(t *testing.T) {
	now := time.Unix(1000, 0).UTC()
	approved := now.Add(-2 * time.Hour)
	request := Request{ID: "e1", RepositoryID: "repo", Branch: "main", Scope: []string{"*"}, Reason: "incident", Approver: "admin", ApprovedAt: &approved, ExpiresAt: now.Add(-time.Minute)}
	if request.Active(now) {
		t.Fatal("expired exception remained active")
	}
}
