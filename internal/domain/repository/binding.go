package repository

import (
	"errors"
	"strings"
	"time"
)

var ErrBinding = errors.New("repository binding is invalid")

type Binding struct {
	RepositoryID string
	Provider     string
	Endpoint     string
	Worktree     string
	LastChecked  time.Time
	Healthy      bool
	Version      int64
}

func NewBinding(repositoryID, provider, endpoint, worktree string) (Binding, error) {
	if strings.TrimSpace(repositoryID) == "" || strings.TrimSpace(provider) == "" || strings.TrimSpace(worktree) == "" {
		return Binding{}, ErrBinding
	}
	if strings.ContainsAny(worktree, ";&|`$<>\n\r") {
		return Binding{}, ErrBinding
	}
	return Binding{RepositoryID: repositoryID, Provider: provider, Endpoint: endpoint, Worktree: worktree, Version: 1}, nil
}

func (b *Binding) Check(at time.Time, healthy bool) error {
	if b.RepositoryID == "" || b.Worktree == "" {
		return ErrBinding
	}
	b.Healthy = healthy
	b.LastChecked = at.UTC()
	b.Version++
	return nil
}

func (b Binding) Available(now time.Time, maxAge time.Duration) bool {
	return b.Healthy && !b.LastChecked.IsZero() && maxAge > 0 && now.UTC().Sub(b.LastChecked) <= maxAge
}

func (b Binding) Clone() Binding { return b }
