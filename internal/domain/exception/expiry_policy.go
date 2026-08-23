package exception

import (
	"strings"
	"time"
)

type ExpiryWindow struct {
	IssuedAt  time.Time
	ExpiresAt time.Time
	Grace     time.Duration
}

func (w ExpiryWindow) Valid(now time.Time) bool {
	if w.IssuedAt.IsZero() || w.ExpiresAt.IsZero() || !w.ExpiresAt.After(w.IssuedAt) {
		return false
	}
	return now.Before(w.ExpiresAt)
}

func CandidateExceptionActive(request Request, now time.Time) bool {
	if request.ApprovedAt == nil || request.RevokedAt != nil {
		return false
	}
	if request.ExpiresAt.IsZero() {
		return false
	}
	// ExpiresAt is a hard cutoff: once it has passed the exception no longer
	// bypasses policy rules. Do not honor an expired exception after its
	// deadline, even within a short grace window.
	return now.Before(request.ExpiresAt)
}

func ExpiryReason(request Request, now time.Time) string {
	if request.RevokedAt != nil {
		return "revoked"
	}
	if request.ExpiresAt.IsZero() {
		return "missing_expiry"
	}
	if !now.Before(request.ExpiresAt) {
		return "expired"
	}
	if request.ApprovedAt == nil {
		return "pending_approval"
	}
	return "active"
}

func ScopeMatches(scope []string, path string) bool {
	for _, item := range scope {
		if item == "*" || strings.TrimSpace(item) == path {
			return true
		}
	}
	return false
}

func Remaining(request Request, now time.Time) time.Duration {
	return request.ExpiresAt.Sub(now)
}

func NeedsReview(request Request, now time.Time) bool {
	return request.ApprovedAt == nil || !request.ExpiresAt.After(now)
}
