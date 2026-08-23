package merge

import "time"

type State string

const (
	Draft     State = "draft"
	Open      State = "open"
	Reviewing State = "reviewing"
	Approved  State = "approved"
	Merged    State = "merged"
	Closed    State = "closed"
)

type Request struct {
	ID           string
	RepositoryID string
	Source       string
	Target       string
	Title        string
	Author       string
	State        State
	Version      int64
	Reviewers    map[string]Review
	Checks       map[string]Check
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Review struct {
	Actor    string
	Approved bool
	Comment  string
	Version  int64
	At       time.Time
}
type Check struct {
	Name    string
	Passed  bool
	Details string
	At      time.Time
}

func (r Request) ReadyToMerge() bool {
	if (r.State != Reviewing && r.State != Approved) || len(r.Reviewers) == 0 || len(r.Checks) == 0 {
		return false
	}
	for _, review := range r.Reviewers {
		if !review.Approved {
			return false
		}
	}
	for _, check := range r.Checks {
		if !check.Passed {
			return false
		}
	}
	return true
}
