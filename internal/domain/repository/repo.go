package repository

import "errors"

var (
	ErrRepositoryNotFound = errors.New("repository not found")
	ErrRepositoryConflict = errors.New("repository already exists")
)

type Repository struct {
	ID             string
	OrganizationID string
	Name           string
	DefaultBranch  string
	Protected      map[string]bool
	Connected      bool
	Version        int64
}

func (r Repository) IsProtected(branch string) bool { return r.Protected[branch] }

func (r *Repository) SetConnection(connected bool) {
	r.Connected = connected
	r.Version++
}
