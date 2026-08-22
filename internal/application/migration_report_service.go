package application

import (
	"context"
	"errors"

	"github.com/wyw14/cry-085/internal/domain/migration"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
)

var ErrRiskyMigration = errors.New("migration requires explicit high-risk approval")

type MigrationReportService struct {
	Store *memory.Store
	Clock platform.Clock
}

func (s *MigrationReportService) Preview(ctx context.Context, id string, impacts []migration.Impact) (migration.ImpactSummary, error) {
	if err := s.Store.Context(ctx); err != nil {
		return migration.ImpactSummary{}, err
	}
	plan, ok := s.Store.Migrations[id]
	if !ok {
		return migration.ImpactSummary{}, memory.ErrNotFound
	}
	summary := migration.SummarizeImpacts(impacts)
	if err := s.Store.Context(ctx); err != nil {
		return migration.ImpactSummary{}, err
	}
	if summary.RepositoryCount != len(plan.RepositoryIDs) {
		return migration.ImpactSummary{}, migration.ErrMigrationState
	}
	return summary, nil
}

func (s *MigrationReportService) Apply(ctx context.Context, id string, summary migration.ImpactSummary, allowHighRisk bool) (migration.Plan, error) {
	if err := s.Store.Context(ctx); err != nil {
		return migration.Plan{}, err
	}
	var plan migration.Plan
	var err error
	s.Store.WithLock(func() {
		plan, _ = s.Store.Migrations[id]
		if !plan.CanApply(summary, allowHighRisk) {
			err = ErrRiskyMigration
			return
		}
		err = plan.Apply(s.Clock.Now())
		if err == nil {
			s.Store.Migrations[id] = plan
		}
	})
	return plan, err
}
