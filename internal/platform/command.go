package platform

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var ErrCommandRejected = errors.New("git command rejected")

type CommandRunner struct {
	Timeout time.Duration
	Root    string
}
type CommandResult struct {
	Output string
	Code   int
}

func (r CommandRunner) Run(ctx context.Context, args ...string) (CommandResult, error) {
	if len(args) == 0 || !allowed(args[0]) || r.Root == "" {
		return CommandResult{}, ErrCommandRejected
	}
	for _, arg := range args[1:] {
		if strings.ContainsAny(arg, ";&|`$<>\n\r") || filepath.IsAbs(arg) {
			return CommandResult{}, ErrCommandRejected
		}
	}
	limit := r.Timeout
	if limit <= 0 {
		limit = 5 * time.Second
	}
	callCtx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	cmd := exec.CommandContext(callCtx, "git", args...)
	cmd.Dir = r.Root
	out, err := cmd.CombinedOutput()
	result := CommandResult{Output: string(out)}
	if cmd.ProcessState != nil {
		result.Code = cmd.ProcessState.ExitCode()
	}
	return result, err
}
func allowed(value string) bool {
	switch value {
	case "status", "show-ref", "branch", "rev-parse", "log", "diff":
		return true
	default:
		return false
	}
}
