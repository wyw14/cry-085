package application

import (
	"context"
	"github.com/wyw14/cry-085/internal/domain/migration"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
)

type MigrationService struct {
	Store *memory.Store
	Clock platform.Clock
	IDs   platform.IDGenerator
}

func (s *MigrationService) Plan(ctx context.Context, from, to string, repos []string) (migration.Plan, error) {
	if err := s.Store.Context(ctx); err != nil {
		return migration.Plan{}, err
	}
	p := migration.Plan{ID: s.IDs.NewID(), FromTemplate: from, ToTemplate: to, RepositoryIDs: append([]string(nil), repos...), Stage: migration.Planned, CreatedAt: s.Clock.Now(), Version: 1}
	s.Store.WithLock(func() { s.Store.Migrations[p.ID] = p })
	return p, nil
}
func (s *MigrationService) Preview(ctx context.Context, id string, impacts []migration.Impact) (migration.Plan, error) {
	if err := s.Store.Context(ctx); err != nil {
		return migration.Plan{}, err
	}
	return s.change(id, func(p *migration.Plan) error { return p.Preview(impacts) })
}
func (s *MigrationService) Canary(ctx context.Context, id string) (migration.Plan, error) {
	if err := s.Store.Context(ctx); err != nil {
		return migration.Plan{}, err
	}
	return s.change(id, func(p *migration.Plan) error { return p.StartCanary() })
}
func (s *MigrationService) Apply(ctx context.Context, id string) (migration.Plan, error) {
	if err := s.Store.Context(ctx); err != nil {
		return migration.Plan{}, err
	}
	return s.change(id, func(p *migration.Plan) error { return p.Apply(s.Clock.Now()) })
}
func (s *MigrationService) Rollback(ctx context.Context, id string) (migration.Plan, error) {
	if err := s.Store.Context(ctx); err != nil {
		return migration.Plan{}, err
	}
	return s.change(id, func(p *migration.Plan) error { return p.Rollback(s.Clock.Now()) })
}
func (s *MigrationService) change(id string, fn func(*migration.Plan) error) (migration.Plan, error) {
	var p migration.Plan
	var err error
	s.Store.WithLock(func() {
		var ok bool
		p, ok = s.Store.Migrations[id]
		if !ok {
			err = memory.ErrNotFound
			return
		}
		if err = fn(&p); err == nil {
			s.Store.Migrations[id] = p
		}
	})
	return p, err
}
