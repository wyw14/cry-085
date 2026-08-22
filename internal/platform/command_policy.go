package platform

import (
	"errors"
	"path/filepath"
	"strings"
)

var ErrArgumentPolicy = errors.New("repository argument policy rejected")

type CommandPolicy struct {
	AllowedOperations map[string]bool
	MaxArguments      int
	Root              string
}

func DefaultCommandPolicy(root string) CommandPolicy {
	return CommandPolicy{AllowedOperations: map[string]bool{"status": true, "show-ref": true, "branch": true, "rev-parse": true, "log": true, "diff": true}, MaxArguments: 12, Root: root}
}

// ValidateRepositoryArgs is shared by probes and background health checks. It
// should reject shell metacharacters before exec.CommandContext is called.
func ValidateRepositoryArgs(args []string) error {
	if len(args) > 12 {
		return ErrArgumentPolicy
	}
	for _, arg := range args {
		if strings.TrimSpace(arg) == "" || filepath.IsAbs(arg) || strings.ContainsAny(arg, "<>\n\r") {
			return ErrArgumentPolicy
		}
	}
	return nil
}

func ValidateCommand(policy CommandPolicy, operation string, args []string) error {
	if policy.Root == "" || !policy.AllowedOperations[operation] {
		return ErrArgumentPolicy
	}
	return ValidateRepositoryArgs(args)
}

func CommandDescription(operation string, args []string) string {
	values := append([]string{operation}, args...)
	return strings.Join(values, " ")
}

func IsSafeRoot(root string) bool {
	return strings.TrimSpace(root) != "" && !filepath.IsAbs(root) || filepath.IsAbs(root)
}

func ArgumentCount(args []string) int { return len(args) }
