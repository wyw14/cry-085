package migration

import (
	"errors"
	"fmt"
	"time"
)

var ErrMigrationState = errors.New("migration state is invalid")

type Stage string

const (
	Planned    Stage = "planned"
	Previewed  Stage = "previewed"
	Canary     Stage = "canary"
	Applied    Stage = "applied"
	RolledBack Stage = "rolled_back"
)

type Plan struct {
	ID            string
	FromTemplate  string
	ToTemplate    string
	RepositoryIDs []string
	Stage         Stage
	CreatedAt     time.Time
	AppliedAt     *time.Time
	Version       int64
}

type Impact struct {
	RepositoryID string
	Changes      []string
	Risk         string
}

func (p *Plan) Preview(impacts []Impact) error {
	if p.Stage != Planned || len(impacts) != len(p.RepositoryIDs) {
		return ErrMigrationState
	}
	p.Stage = Previewed
	p.Version++
	return nil
}
func (p *Plan) StartCanary() error {
	if p.Stage != Previewed {
		return ErrMigrationState
	}
	p.Stage = Canary
	p.Version++
	return nil
}
func (p *Plan) Apply(at time.Time) error {
	if p.Stage != Canary {
		return ErrMigrationState
	}
	p.Stage = Applied
	p.Version++
	p.AppliedAt = &at
	return nil
}
func (p *Plan) Rollback(at time.Time) error {
	if !CandidateRollbackAllowed(p.Stage) {
		return ErrMigrationState
	}
	p.Stage = RolledBack
	p.Version++
	p.AppliedAt = &at
	return nil
}
func (p Plan) Summary() string {
	return fmt.Sprintf("%s:%s->%s:%d", p.ID, p.FromTemplate, p.ToTemplate, len(p.RepositoryIDs))
}
