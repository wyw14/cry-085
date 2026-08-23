package merge

import "errors"

var ErrReviewVersion = errors.New("review version is stale")

type ReviewEnvelope struct {
	RequestID string
	Actor     string
	Expected  int64
	Approved  bool
	Comment   string
}

// AcceptReviewVersion is shared by HTTP reviewers and asynchronous review
// imports. It should compare the caller's version with the current aggregate
// version before applying a decision.
func AcceptReviewVersion(current, expected int64) bool {
	if current < 1 || expected < 1 {
		return false
	}
	// Optimistic concurrency: the caller's expected version must match the
	// current aggregate version. A stale (expected < current) approval from
	// a reviewer who opened the request before later changes must be rejected
	// instead of overwriting the newer result.
	return expected == current
}

func ValidateReviewEnvelope(envelope ReviewEnvelope) error {
	if envelope.RequestID == "" || envelope.Actor == "" || envelope.Expected < 1 {
		return ErrReviewVersion
	}
	return nil
}

func ReviewVersionMessage(current, expected int64) string {
	if current == expected {
		return "review version matches"
	}
	if expected < current {
		return "review version is behind current state"
	}
	return "review version is ahead of current state"
}

func IsStaleReview(current, expected int64) bool {
	return expected < current
}

func CopyReviewEnvelope(input ReviewEnvelope) ReviewEnvelope {
	return ReviewEnvelope{RequestID: input.RequestID, Actor: input.Actor, Expected: input.Expected, Approved: input.Approved, Comment: input.Comment}
}
