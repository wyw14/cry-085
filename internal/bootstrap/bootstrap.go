package bootstrap

import (
	"context"
	"github.com/wyw14/cry-085/internal/config"
	"github.com/wyw14/cry-085/internal/repository/memory"
	httptransport "github.com/wyw14/cry-085/internal/transport/http"
	"net/http"
)

type App struct {
	cfg     config.Config
	store   *memory.Store
	handler *httptransport.Handler
}

func DefaultConfig() config.Config { return config.Default() }
func New(cfg config.Config) (*App, error) {
	store := memory.New()
	if cfg.SeedDemo {
		store.Seed()
	}
	handler := httptransport.NewHandler(store)
	return &App{cfg: cfg, store: store, handler: handler}, nil
}
func (a *App) Router() http.Handler { return a.handler.Router() }
func (a *App) Shutdown(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
