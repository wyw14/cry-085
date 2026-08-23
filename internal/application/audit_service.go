package application

import (
	"context"
	"github.com/wyw14/cry-085/internal/domain/workflow"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
)

type AuditService struct {
	Store *memory.Store
	Clock platform.Clock
	IDs   platform.IDGenerator
}

func (s *AuditService) Record(ctx context.Context, actor, source, action, reason string, before, after map[string]any) (workflow.AuditEvent, error) {
	if err := s.Store.Context(ctx); err != nil {
		return workflow.AuditEvent{}, err
	}
	e := workflow.NewAudit(s.IDs.NewID(), actor, source, action, reason, before, after, s.Clock.Now())
	s.Store.WithLock(func() { s.Store.Audits = append(s.Store.Audits, e) })
	return e, nil
}
func (s *AuditService) List(ctx context.Context, actor string) ([]workflow.AuditEvent, error) {
	if err := s.Store.Context(ctx); err != nil {
		return nil, err
	}
	s.Store.WithRead(func() {})
	out := make([]workflow.AuditEvent, 0)
	for _, e := range s.Store.Audits {
		if actor == "" || e.Actor == actor {
			out = append(out, e)
		}
	}
	return out, nil
}
