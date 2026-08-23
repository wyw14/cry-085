package application

import (
	"context"
	"github.com/wyw14/cry-085/internal/domain/access"
	"github.com/wyw14/cry-085/internal/domain/merge"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
	"time"
)

type MergeService struct {
	Store *memory.Store
	Clock platform.Clock
	IDs   platform.IDGenerator
}

func (s *MergeService) Open(ctx context.Context, actor, repoID, source, target, title string) (merge.Request, error) {
	if err := s.Store.Context(ctx); err != nil {
		return merge.Request{}, err
	}
	var req merge.Request
	var err error
	s.Store.WithLock(func() {
		repo, ok := s.Store.Repositories[repoID]
		if !ok {
			err = memory.ErrNotFound
			return
		}
		org := s.Store.Organizations[repo.OrganizationID]
		if err = access.CheckResource(org, access.ResourcePermission{OrganizationID: org.ID, RepositoryID: repoID, ActorID: actor, Action: "merge:submit"}); err != nil {
			return
		}
		req = merge.Request{ID: s.IDs.NewID(), RepositoryID: repoID, Source: source, Target: target, Title: title, Author: actor, State: merge.Draft, Version: 1, CreatedAt: s.Clock.Now(), UpdatedAt: s.Clock.Now()}
		err = req.Submit()
		if err == nil {
			s.Store.Requests[req.ID] = req
		}
	})
	return req, err
}
func (s *MergeService) Review(ctx context.Context, actor, id string, expected int64, approved bool, comment string) (merge.Request, error) {
	if err := s.Store.Context(ctx); err != nil {
		return merge.Request{}, err
	}
	var req merge.Request
	var err error
	s.Store.WithLock(func() {
		var ok bool
		req, ok = s.Store.Requests[id]
		if !ok {
			err = memory.ErrNotFound
			return
		}
		if req.State == merge.Open {
			err = req.StartReview()
			if err != nil {
				return
			}
		}
		if err = req.Approve(actor, expected, approved, comment, s.Clock.Now().Unix()); err == nil {
			req.UpdatedAt = s.Clock.Now()
			s.Store.Requests[id] = req
		}
	})
	return req, err
}
func (s *MergeService) Check(ctx context.Context, id, name string, passed bool, details string) (merge.Request, error) {
	if err := s.Store.Context(ctx); err != nil {
		return merge.Request{}, err
	}
	var req merge.Request
	var err error
	s.Store.WithLock(func() {
		var ok bool
		req, ok = s.Store.Requests[id]
		if !ok {
			err = memory.ErrNotFound
			return
		}
		if err = req.AddCheck(name, passed, details, s.Clock.Now().Unix()); err == nil {
			s.Store.Requests[id] = req
		}
	})
	return req, err
}
func (s *MergeService) Merge(ctx context.Context, id string) (merge.Request, error) {
	if err := s.Store.Context(ctx); err != nil {
		return merge.Request{}, err
	}
	var req merge.Request
	var err error
	s.Store.WithLock(func() {
		var ok bool
		req, ok = s.Store.Requests[id]
		if !ok {
			err = memory.ErrNotFound
			return
		}
		if err = req.Merge(); err == nil {
			req.UpdatedAt = time.Now().UTC()
			s.Store.Requests[id] = req
		}
	})
	return req, err
}
