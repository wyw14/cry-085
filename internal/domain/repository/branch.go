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
	if _, err := ResolveBranchRule(template, name, source); err != nil {
		return Branch{}, err
	}
	return Branch{ID: id, RepositoryID: repo.ID, Name: name, Source: source, State: workflow.BranchDraft, Version: 1}, nil
}

func (b *Branch) Transition(action string, protected bool) error {
	next, err := workflow.NextBranchState(b.State, action, protected)
	if err != nil {
		return err
	}
	b.State = next
	b.Version++
	return nil
}
