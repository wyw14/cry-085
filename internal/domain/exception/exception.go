package exception

import (
	"errors"
	"time"
)

var ErrInvalidException = errors.New("exception request is invalid")

type Request struct {
	ID           string
	RepositoryID string
	Branch       string
	Scope        []string
	Reason       string
	Approver     string
	ExpiresAt    time.Time
	ApprovedAt   *time.Time
	RevokedAt    *time.Time
}

func (r Request) Validate(now time.Time) error {
	if r.ID == "" || r.RepositoryID == "" || r.Branch == "" || len(r.Scope) == 0 || r.Reason == "" || r.Approver == "" || r.ExpiresAt.IsZero() {
		return ErrInvalidException
	}
	if !r.ExpiresAt.After(now) {
		return ErrInvalidException
	}
	return nil
}

func (r Request) Active(now time.Time) bool {
	return r.ApprovedAt != nil && r.RevokedAt == nil && r.ExpiresAt.After(now)
}

func (r *Request) Approve(at time.Time) error {
	if err := r.Validate(at); err != nil {
		return err
	}
	r.ApprovedAt = &at
	return nil
}

func (r *Request) Revoke(at time.Time) error {
	if r.ApprovedAt == nil || r.RevokedAt != nil {
		return ErrInvalidException
	}
	r.RevokedAt = &at
	return nil
}
