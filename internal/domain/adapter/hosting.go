package adapter

import (
	"context"
	"errors"
	"strings"
)

var ErrHosting = errors.New("hosting operation rejected")

type BranchInfo struct {
	Name      string
	Commit    string
	Protected bool
}
type Hosting interface {
	CheckConnection(context.Context) error
	Branches(context.Context, string) ([]BranchInfo, error)
	CreateBranch(context.Context, string, string, string) error
}
type LocalHosting struct {
	Root           string
	BranchesByRepo map[string][]BranchInfo
}

func (a *LocalHosting) CheckConnection(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		if strings.TrimSpace(a.Root) == "" {
			return ErrHosting
		}
		return nil
	}
}
func (a *LocalHosting) Branches(ctx context.Context, repo string) ([]BranchInfo, error) {
	if err := a.CheckConnection(ctx); err != nil {
		return nil, err
	}
	return append([]BranchInfo(nil), a.BranchesByRepo[repo]...), nil
}
func (a *LocalHosting) CreateBranch(ctx context.Context, repo, name, source string) error {
	if err := a.CheckConnection(ctx); err != nil {
		return err
	}
	if name == "" || source == "" {
		return ErrHosting
	}
	for _, b := range a.BranchesByRepo[repo] {
		if b.Name == name {
			return ErrHosting
		}
	}
	a.BranchesByRepo[repo] = append(a.BranchesByRepo[repo], BranchInfo{Name: name, Commit: source})
	return nil
}
