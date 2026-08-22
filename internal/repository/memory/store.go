package memory

import (
	"context"
	"errors"
	"github.com/wyw14/cry-085/internal/domain/access"
	"github.com/wyw14/cry-085/internal/domain/exception"
	"github.com/wyw14/cry-085/internal/domain/merge"
	"github.com/wyw14/cry-085/internal/domain/migration"
	"github.com/wyw14/cry-085/internal/domain/repository"
	"github.com/wyw14/cry-085/internal/domain/workflow"
	"sync"
)

var ErrNotFound = errors.New("memory record not found")

type Store struct {
	mu            sync.RWMutex
	Organizations map[string]access.Organization
	Teams         map[string]access.Team
	Repositories  map[string]repository.Repository
	Bindings      map[string]repository.Binding
	Templates     map[string]workflow.Template
	Branches      map[string]repository.Branch
	Requests      map[string]merge.Request
	Exceptions    map[string]exception.Request
	Migrations    map[string]migration.Plan
	Audits        []workflow.AuditEvent
}

func New() *Store {
	return &Store{Organizations: map[string]access.Organization{}, Teams: map[string]access.Team{}, Repositories: map[string]repository.Repository{}, Bindings: map[string]repository.Binding{}, Templates: map[string]workflow.Template{}, Branches: map[string]repository.Branch{}, Requests: map[string]merge.Request{}, Exceptions: map[string]exception.Request{}, Migrations: map[string]migration.Plan{}}
}
func (s *Store) WithLock(fn func()) { s.mu.Lock(); defer s.mu.Unlock(); fn() }
func (s *Store) WithRead(fn func()) { s.mu.RLock(); defer s.mu.RUnlock(); fn() }
func (s *Store) Context(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
