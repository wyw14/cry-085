package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/wyw14/cry-085/internal/domain/access"
	"github.com/wyw14/cry-085/internal/domain/adapter"
	"github.com/wyw14/cry-085/internal/domain/repository"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
)

var ErrRepositoryAccess = errors.New("repository operation is not authorized")

type RepositoryService struct {
	Store   *memory.Store
	Clock   platform.Clock
	Hosting adapter.Hosting
}

func (s *RepositoryService) Bind(ctx context.Context, actor, repositoryID, provider, endpoint, worktree string) (repository.Binding, error) {
	if err := s.Store.Context(ctx); err != nil {
		return repository.Binding{}, err
	}
	repo, ok := s.Store.Repositories[repositoryID]
	if !ok {
		return repository.Binding{}, repository.ErrRepositoryNotFound
	}
	org := s.Store.Organizations[repo.OrganizationID]
	if err := access.CheckResource(org, access.ResourcePermission{OrganizationID: org.ID, RepositoryID: repo.ID, ActorID: actor, Action: "repository:admin"}); err != nil {
		return repository.Binding{}, ErrRepositoryAccess
	}
	binding, err := repository.NewBinding(repositoryID, provider, endpoint, worktree)
	if err != nil {
		return repository.Binding{}, err
	}
	if s.Hosting != nil {
		if err := s.Hosting.CheckConnection(ctx); err != nil {
			return repository.Binding{}, err
		}
	}
	s.Store.WithLock(func() { s.Store.Bindings[repositoryID] = binding })
	return binding, nil
}

func (s *RepositoryService) Check(ctx context.Context, actor, repositoryID string) (repository.Binding, error) {
	if err := s.Store.Context(ctx); err != nil {
		return repository.Binding{}, err
	}
	repo, ok := s.Store.Repositories[repositoryID]
	if !ok {
		return repository.Binding{}, repository.ErrRepositoryNotFound
	}
	org := s.Store.Organizations[repo.OrganizationID]
	if !org.Can(actor, "repository:read") {
		return repository.Binding{}, ErrRepositoryAccess
	}
	binding, ok := s.Store.Bindings[repositoryID]
	if !ok {
		return repository.Binding{}, memory.ErrNotFound
	}
	healthy := true
	if s.Hosting != nil {
		healthy = s.Hosting.CheckConnection(ctx) == nil
	}
	_ = binding.Check(s.Clock.Now(), healthy)
	s.Store.WithLock(func() { s.Store.Bindings[repositoryID] = binding })
	return binding, nil
}

func (s *RepositoryService) Disconnect(ctx context.Context, actor, repositoryID string) error {
	if err := s.Store.Context(ctx); err != nil {
		return err
	}
	repo, ok := s.Store.Repositories[repositoryID]
	if !ok {
		return repository.ErrRepositoryNotFound
	}
	org := s.Store.Organizations[repo.OrganizationID]
	if !org.Can(actor, "repository:admin") {
		return ErrRepositoryAccess
	}
	s.Store.WithLock(func() {
		delete(s.Store.Bindings, repositoryID)
		repo.Connected = false
		repo.Version++
		s.Store.Repositories[repositoryID] = repo
	})
	return nil
}

func ValidateWorktree(path string) error {
	if strings.TrimSpace(path) == "" || strings.ContainsAny(path, ";&|`$<>\n\r") {
		return repository.ErrRepositoryConflict
	}
	return nil
}

func BindingFresh(binding repository.Binding, now time.Time) bool {
	return binding.Available(now, 10*time.Minute)
}
