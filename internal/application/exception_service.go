package application

import (
	"context"
	"github.com/wyw14/cry-085/internal/domain/exception"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
	"time"
)

type ExceptionService struct {
	Store *memory.Store
	Clock platform.Clock
	IDs   platform.IDGenerator
}

func (s *ExceptionService) Request(ctx context.Context, repo, branch, reason, approver string, scope []string, expires time.Time) (exception.Request, error) {
	if err := s.Store.Context(ctx); err != nil {
		return exception.Request{}, err
	}
	r := exception.Request{ID: s.IDs.NewID(), RepositoryID: repo, Branch: branch, Reason: reason, Approver: approver, Scope: append([]string(nil), scope...), ExpiresAt: expires}
	if err := r.Validate(s.Clock.Now()); err != nil {
		return exception.Request{}, err
	}
	s.Store.WithLock(func() { s.Store.Exceptions[r.ID] = r })
	return r, nil
}
func (s *ExceptionService) Approve(ctx context.Context, id string) (exception.Request, error) {
	if err := s.Store.Context(ctx); err != nil {
		return exception.Request{}, err
	}
	var r exception.Request
	var err error
	s.Store.WithLock(func() {
		var ok bool
		r, ok = s.Store.Exceptions[id]
		if !ok {
			err = memory.ErrNotFound
			return
		}
		if err = r.Approve(s.Clock.Now()); err == nil {
			s.Store.Exceptions[id] = r
		}
	})
	return r, err
}
func (s *ExceptionService) Active(ctx context.Context, id string) (bool, error) {
	if err := s.Store.Context(ctx); err != nil {
		return false, err
	}
	s.Store.WithRead(func() {})
	r, ok := s.Store.Exceptions[id]
	if !ok {
		return false, memory.ErrNotFound
	}
	return r.Active(s.Clock.Now()), nil
}
