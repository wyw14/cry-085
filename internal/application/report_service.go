package application

import (
	"context"
	"github.com/wyw14/cry-085/internal/domain/report"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
	"sort"
)

type ReportService struct {
	Store *memory.Store
	Clock platform.Clock
}

func (s *ReportService) Build(ctx context.Context, repoID string) (report.ComplianceReport, error) {
	if err := s.Store.Context(ctx); err != nil {
		return report.ComplianceReport{}, err
	}
	out := report.ComplianceReport{RepositoryID: repoID, GeneratedAt: s.Clock.Now(), Score: 100}
	s.Store.WithRead(func() {
		for _, b := range s.Store.Branches {
			if b.RepositoryID == repoID {
				out.Branches++
				if b.State != "active" {
					out.Score -= 5
				}
			}
		}
		for _, r := range s.Store.Requests {
			if r.RepositoryID == repoID && r.State != "merged" && r.State != "closed" {
				out.OpenRequests++
				out.Score -= 5
			}
		}
		for _, e := range s.Store.Exceptions {
			if e.RepositoryID == repoID && e.Active(s.Clock.Now()) {
				out.Exceptions++
			}
		}
	})
	sort.Strings(out.BlockedReasons)
	return out, nil
}
