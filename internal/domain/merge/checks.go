package merge

import (
	"errors"
	"sort"
)

var ErrReviewMatrix = errors.New("review matrix is incomplete")

type ReviewMatrix struct {
	RequiredApprovals int
	RequiredChecks    []string
}

func (m ReviewMatrix) Validate() error {
	if m.RequiredApprovals < 1 {
		return ErrReviewMatrix
	}
	seen := make(map[string]struct{}, len(m.RequiredChecks))
	for _, name := range m.RequiredChecks {
		if name == "" {
			return ErrReviewMatrix
		}
		if _, exists := seen[name]; exists {
			return ErrReviewMatrix
		}
		seen[name] = struct{}{}
	}
	return nil
}

func (r Request) Decision(matrix ReviewMatrix) (Decision, error) {
	if err := matrix.Validate(); err != nil {
		return Decision{}, err
	}
	approved := 0
	for _, review := range r.Reviewers {
		if review.Approved {
			approved++
		}
	}
	missingReviews := matrix.RequiredApprovals - approved
	if missingReviews < 0 {
		missingReviews = 0
	}
	missingChecks := make([]string, 0)
	for _, required := range matrix.RequiredChecks {
		check, ok := r.Checks[required]
		if !ok || !check.Passed {
			missingChecks = append(missingChecks, required)
		}
	}
	sort.Strings(missingChecks)
	return Decision{Ready: r.State == Approved && missingReviews == 0 && len(missingChecks) == 0, MissingReviews: missingReviews, MissingChecks: missingChecks}, nil
}

type Decision struct {
	Ready          bool
	MissingReviews int
	MissingChecks  []string
}

func (d Decision) Reasons() []string {
	reasons := make([]string, 0, len(d.MissingChecks)+1)
	if d.MissingReviews > 0 {
		reasons = append(reasons, "missing_approvals")
	}
	for _, check := range d.MissingChecks {
		reasons = append(reasons, "check:"+check)
	}
	return reasons
}
