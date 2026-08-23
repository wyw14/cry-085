package repository

import (
	"errors"
	"github.com/wyw14/cry-085/internal/domain/workflow"
	"strings"
)

var ErrBranchName = errors.New("branch name is invalid")

type Branch struct {
	ID           string
	RepositoryID string
	Name         string
	Source       string
	State        workflow.BranchState
	Version      int64
}

func NewBranch(id string, repo Repository, template workflow.Template, name, source string) (Branch, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(name) == "" {
		return Branch{}, ErrBranchName
	}
	if _, err := template.Branch(name, source); err != nil {
		return Branch{}, err
	}
	return Branch{ID: id, RepositoryID: repo.ID, Name: name, Source: source, State: workflow.BranchDraft, Version: 1}, nil
}

func (b *Branch) Transition(action string, protected bool) error {
	decision := EvaluateTransition(b.State, action, protected)
	if !decision.Allowed {
		return decision.Err
	}
	if decision.State != b.State {
		b.State = decision.State
	}
	b.Version++
	return nil
}
