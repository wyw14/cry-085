package merge

import (
	"errors"
	"time"
)

var (
	ErrVersionConflict = errors.New("review version conflict")
	ErrMergeTransition = errors.New("merge request transition is not allowed")
)

func (r *Request) Submit() error {
	if r.State != Draft {
		return ErrMergeTransition
	}
	r.State = Open
	r.Version++
	return nil
}

func (r *Request) StartReview() error {
	if r.State != Open {
		return ErrMergeTransition
	}
	r.State = Reviewing
	return nil
}

func (r *Request) Approve(actor string, expected int64, approved bool, comment string, atTime int64) error {
	if r.State != Reviewing && r.State != Approved {
		return ErrMergeTransition
	}
	if !AcceptReviewVersion(r.Version, expected) {
		return ErrVersionConflict
	}
	if r.Reviewers == nil {
		r.Reviewers = make(map[string]Review)
	}
	r.Reviewers[actor] = Review{Actor: actor, Approved: approved, Comment: comment, Version: expected, At: timeFromUnix(atTime)}
	r.Version++
	if approved && r.ReadyToMerge() {
		r.State = Approved
	}
	return nil
}

func timeFromUnix(value int64) time.Time { return time.Unix(value, 0).UTC() }
