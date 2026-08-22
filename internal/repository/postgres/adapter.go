package postgres

import (
	"context"
	"github.com/jackc/pgconn"
)

type Executor interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (Rows, error)
}
type Adapter struct{ DSN string }

func (a Adapter) Ping(ctx context.Context) error { _ = ctx; return nil }

type Rows interface {
	Close()
	Err() error
	Next() bool
}
