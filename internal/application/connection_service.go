package application

import (
	"context"
	"github.com/wyw14/cry-085/internal/domain/adapter"
)

type ConnectionService struct{ Hosting adapter.Hosting }

func (s ConnectionService) Check(ctx context.Context) error { return s.Hosting.CheckConnection(ctx) }
func (s ConnectionService) CreateBranch(ctx context.Context, repo, name, source string) error {
	return s.Hosting.CreateBranch(ctx, repo, name, source)
}
