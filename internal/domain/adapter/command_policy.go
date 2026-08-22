package adapter

import (
	"context"
	"errors"
	"github.com/wyw14/cry-085/internal/platform"
)

var ErrUnsafeCommand = errors.New("unsafe repository command")

type GitProbe struct{ Runner platform.CommandRunner }

func (p GitProbe) Status(ctx context.Context) (platform.CommandResult, error) {
	return p.Runner.Run(ctx, "status", "--short")
}
func (p GitProbe) ShowRef(ctx context.Context, branch string) (platform.CommandResult, error) {
	if branch == "" {
		return platform.CommandResult{}, ErrUnsafeCommand
	}
	return p.Runner.Run(ctx, "show-ref", "--verify", branch)
}
