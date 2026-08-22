package workflow

type BranchState string

const (
	BranchDraft    BranchState = "draft"
	BranchReady    BranchState = "ready"
	BranchActive   BranchState = "active"
	BranchArchived BranchState = "archived"
)

func NextBranchState(current BranchState, action string, protected bool) (BranchState, error) {
	if protected && action == "direct_write" {
		return current, ErrInvalidTransition
	}
	switch current {
	case BranchDraft:
		if action == "validate" {
			return BranchReady, nil
		}
	case BranchReady:
		if action == "activate" {
			return BranchActive, nil
		}
	case BranchActive:
		if action == "archive" {
			return BranchArchived, nil
		}
	}
	return current, ErrInvalidTransition
}

func ValidBranchState(state BranchState) bool {
	switch state {
	case BranchDraft, BranchReady, BranchActive, BranchArchived:
		return true
	default:
		return false
	}
}
