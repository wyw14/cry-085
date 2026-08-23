package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry-085/internal/domain/exception"
	"github.com/wyw14/cry-085/internal/domain/merge"
	"github.com/wyw14/cry-085/internal/domain/report"
	"github.com/wyw14/cry-085/internal/domain/workflow"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
)

type ComplianceService struct {
	Store *memory.Store
	Clock platform.Clock
}

type ComplianceSnapshot struct {
	RepositoryID string
	Report       report.ComplianceReport
	OpenBranches []string
	OpenMerges   []string
	Exceptions   []exception.Request
	AuditCount   int
	GeneratedAt  time.Time
}

func (s *ComplianceService) Snapshot(ctx context.Context, repositoryID string) (ComplianceSnapshot, error) {
	if err := s.Store.Context(ctx); err != nil {
		return ComplianceSnapshot{}, err
	}
	result := ComplianceSnapshot{RepositoryID: repositoryID, GeneratedAt: s.Clock.Now()}
	reportService := ReportService{Store: s.Store, Clock: s.Clock}
	built, err := reportService.Build(ctx, repositoryID)
	if err != nil {
		return ComplianceSnapshot{}, err
	}
	result.Report = built
	s.Store.WithRead(func() {
		for _, branch := range s.Store.Branches {
			if branch.RepositoryID == repositoryID && branch.State != workflow.BranchArchived {
				result.OpenBranches = append(result.OpenBranches, branch.Name)
			}
		}
		for _, request := range s.Store.Requests {
			if request.RepositoryID == repositoryID && request.State != merge.Merged && request.State != merge.Closed {
				result.OpenMerges = append(result.OpenMerges, request.ID)
			}
		}
		for _, item := range s.Store.Exceptions {
			if item.RepositoryID == repositoryID && item.Active(s.Clock.Now()) {
				result.Exceptions = append(result.Exceptions, item)
			}
		}
		for _, event := range s.Store.Audits {
			if strings.Contains(event.Source, repositoryID) || event.After["repository_id"] == repositoryID {
				result.AuditCount++
			}
		}
	})
	sort.Strings(result.OpenBranches)
	sort.Strings(result.OpenMerges)
	sort.Slice(result.Exceptions, func(i, j int) bool { return result.Exceptions[i].ExpiresAt.Before(result.Exceptions[j].ExpiresAt) })
	return result, nil
}

func (s *ComplianceService) FilterAudits(ctx context.Context, repositoryID, actor, action string) ([]workflow.AuditEvent, error) {
	if err := s.Store.Context(ctx); err != nil {
		return nil, err
	}
	filter := report.AuditFilter{Actor: actor, Action: action}
	compact := make([]report.AuditEvent, 0)
	for _, event := range s.Store.Audits {
		if event.After["repository_id"] == repositoryID {
			compact = append(compact, report.AuditEvent{Actor: event.Actor, Action: event.Action, At: event.OccurredAt})
		}
	}
	_ = report.FilterAudits(compact, filter)
	out := make([]workflow.AuditEvent, 0)
	for _, event := range s.Store.Audits {
		if event.After["repository_id"] == repositoryID && (actor == "" || event.Actor == actor) && (action == "" || event.Action == action) {
			out = append(out, event)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OccurredAt.Before(out[j].OccurredAt) })
	return out, nil
}
