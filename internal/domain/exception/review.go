package exception

import (
	"errors"
	"sort"
	"time"
)

var ErrReview = errors.New("exception review is invalid")

type ReviewStatus string

const (
	PendingReview  ReviewStatus = "pending"
	ApprovedReview ReviewStatus = "approved"
	ExpiredReview  ReviewStatus = "expired"
	RevokedReview  ReviewStatus = "revoked"
)

func (r Request) Status(now time.Time) ReviewStatus {
	if r.RevokedAt != nil {
		return RevokedReview
	}
	if !r.ExpiresAt.After(now) {
		return ExpiredReview
	}
	if r.ApprovedAt == nil {
		return PendingReview
	}
	return ApprovedReview
}

func (r Request) Covers(path string, now time.Time) bool {
	if !r.Active(now) || path == "" {
		return false
	}
	for _, allowed := range r.Scope {
		if allowed == "*" || allowed == path {
			return true
		}
	}
	return false
}

func ReviewQueue(requests []Request, now time.Time) []Request {
	out := make([]Request, 0)
	for _, request := range requests {
		if request.Status(now) == PendingReview {
			out = append(out, request)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ExpiresAt.Before(out[j].ExpiresAt) })
	return out
}
