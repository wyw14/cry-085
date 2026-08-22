package integration

import (
	"context"
	"github.com/wyw14/cry-085/internal/repository/memory"
	"testing"
)

func TestOfflineSeedIsDeterministic(t *testing.T) {
	s := memory.New()
	s.Seed()
	if len(s.Templates) != 1 || len(s.Repositories) != 1 {
		t.Fatal("seed incomplete")
	}
	if err := s.Context(context.Background()); err != nil {
		t.Fatal(err)
	}
}
