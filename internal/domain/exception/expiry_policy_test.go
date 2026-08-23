package exception

import (
	"testing"
	"time"
)

func approvedRequest(expiresAt time.Time) Request {
	approved := expiresAt.Add(-time.Hour)
	return Request{
		ID:         "exc-1",
		Branch:     "feature/demo",
		Scope:      []string{"*"},
		Reason:     "hotfix",
		Approver:   "user-admin",
		ExpiresAt:  expiresAt,
		ApprovedAt: &approved,
	}
}

func TestExpiredExceptionNotActivePastDeadline(t *testing.T) {
	deadline := time.Unix(1000, 0)
	req := approvedRequest(deadline)

	// Before the deadline the exception is active and bypasses rules.
	if !req.Active(deadline.Add(-time.Minute)) {
		t.Fatal("exception should be active before its deadline")
	}

	// Exactly at the deadline the exception is no longer active.
	if req.Active(deadline) {
		t.Fatal("exception must not be active at its deadline")
	}

	// After the deadline — even within what used to be a grace window — the
	// exception must not bypass rules.
	if req.Active(deadline.Add(time.Minute)) {
		t.Fatal("expired exception must not remain active within grace window")
	}
	if req.Covers("any/path", deadline.Add(time.Minute)) {
		t.Fatal("expired exception must not cover paths after its deadline")
	}
}

func TestCandidateExceptionActiveRejectsExpiredWithinGrace(t *testing.T) {
	deadline := time.Unix(1000, 0)
	req := approvedRequest(deadline)

	// A time strictly after ExpiresAt, but less than the previous 15m grace,
	// must report the exception as inactive.
	if CandidateExceptionActive(req, deadline.Add(5*time.Minute)) {
		t.Fatal("expired exception must not be active within former grace window")
	}
}

func TestExpiryReasonReportsExpiredAfterDeadline(t *testing.T) {
	deadline := time.Unix(1000, 0)
	req := approvedRequest(deadline)

	if got := ExpiryReason(req, deadline.Add(time.Minute)); got != "expired" {
		t.Fatalf("expected expired reason, got %q", got)
	}
	if got := req.Status(deadline.Add(time.Minute)); got != ExpiredReview {
		t.Fatalf("expected expired status, got %q", got)
	}
}
