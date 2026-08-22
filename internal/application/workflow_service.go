package application

import (
	"context"
	"errors"
	"fmt"
	"github.com/wyw14/cry-085/internal/domain/access"
	"github.com/wyw14/cry-085/internal/domain/repository"
	"github.com/wyw14/cry-085/internal/domain/workflow"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
)

var ErrConflict = errors.New("application conflict")

type WorkflowService struct {
	Store *memory.Store
	Clock platform.Clock
	IDs   platform.IDGenerator
}

func (s *WorkflowService) CreateBranch(ctx context.Context, actor, repoID, templateID, name, source string) (repository.Branch, error) {
	if err := s.Store.Context(ctx); err != nil {
		return repository.Branch{}, err
	}
	var branch repository.Branch
	var err error
	s.Store.WithLock(func() {
		repo, ok := s.Store.Repositories[repoID]
		if !ok {
			err = repository.ErrRepositoryNotFound
			return
		}
		org := s.Store.Organizations[repo.OrganizationID]
		if err = access.CheckResource(org, access.ResourcePermission{OrganizationID: org.ID, RepositoryID: repoID, ActorID: actor, Action: "branch:create"}); err != nil {
			return
		}
		tmpl, ok := s.Store.Templates[templateID]
		if !ok {
			err = workflow.ErrInvalidTemplate
			return
		}
		branch, err = repository.NewBranch(s.IDs.NewID(), repo, tmpl, name, source)
		if err != nil {
			return
		}
		s.Store.Branches[branch.ID] = branch
	})
	return branch, err
}
func (s *WorkflowService) TransitionBranch(ctx context.Context, actor, branchID, action string, expected int64) error {
	if err := s.Store.Context(ctx); err != nil {
		return err
	}
	var err error
	s.Store.WithLock(func() {
		b, ok := s.Store.Branches[branchID]
		if !ok {
			err = memory.ErrNotFound
			return
		}
		repo := s.Store.Repositories[b.RepositoryID]
		org := s.Store.Organizations[repo.OrganizationID]
		if err = access.CheckResource(org, access.ResourcePermission{OrganizationID: org.ID, RepositoryID: repo.ID, ActorID: actor, Action: "branch:create"}); err != nil {
			return
		}
		if expected != b.Version {
			err = ErrConflict
			return
		}
		err = b.Transition(action, repo.IsProtected(b.Name))
		if err == nil {
			s.Store.Branches[b.ID] = b
		}
	})
	return err
}
func (s *WorkflowService) ExplainBranch(branchID string) string {
	b, ok := s.Store.Branches[branchID]
	if !ok {
		return ""
	}
	return fmt.Sprintf("%s:%s:%s", b.ID, b.Name, b.State)
}
