package application

import (
	"context"
	"sort"
	"time"

	"github.com/wyw14/cry-085/internal/domain/exception"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
)

type ExceptionReviewService struct {
	Store *memory.Store
	Clock platform.Clock
}

func (s *ExceptionReviewService) Queue(ctx context.Context, repositoryID string) ([]exception.Request, error) {
	if err := s.Store.Context(ctx); err != nil {
		return nil, err
	}
	requests := make([]exception.Request, 0)
	s.Store.WithRead(func() {
		for _, request := range s.Store.Exceptions {
			if request.RepositoryID == repositoryID {
				requests = append(requests, request)
			}
		}
	})
	return exception.ReviewQueue(requests, s.Clock.Now()), nil
}

func (s *ExceptionReviewService) Revoke(ctx context.Context, id string, at time.Time) error {
	if err := s.Store.Context(ctx); err != nil {
		return err
	}
	var err error
	s.Store.WithLock(func() {
		request, ok := s.Store.Exceptions[id]
		if !ok {
			err = memory.ErrNotFound
			return
		}
		err = request.Revoke(at.UTC())
		if err == nil {
			s.Store.Exceptions[id] = request
		}
	})
	return err
}

func (s *ExceptionReviewService) Expired(ctx context.Context, repositoryID string) ([]exception.Request, error) {
	if err := s.Store.Context(ctx); err != nil {
		return nil, err
	}
	result := make([]exception.Request, 0)
	now := s.Clock.Now()
	s.Store.WithRead(func() {
		for _, request := range s.Store.Exceptions {
			if request.RepositoryID == repositoryID && request.Status(now) == exception.ExpiredReview {
				result = append(result, request)
			}
		}
	})
	sort.Slice(result, func(i, j int) bool { return result[i].ExpiresAt.Before(result[j].ExpiresAt) })
	return result, nil
}
