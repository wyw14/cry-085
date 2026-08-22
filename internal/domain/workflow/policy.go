package workflow

import (
	"errors"
	"regexp"
	"strings"
)

var ErrCommitPolicy = errors.New("commit does not satisfy workflow policy")

type Commit struct {
	Hash      string
	Subject   string
	Author    string
	Signed    bool
	Files     []string
	CreatedAt string
}

type PolicyResult struct {
	Allowed bool
	Reasons []string
}

func CheckCommit(commit Commit, rules CommitRules) PolicyResult {
	result := PolicyResult{Allowed: true}
	subject := strings.TrimSpace(commit.Subject)
	if rules.RequireSigned && !commit.Signed {
		result.Allowed = false
		result.Reasons = append(result.Reasons, "signature_required")
	}
	if rules.MaxSubject > 0 && len([]rune(subject)) > rules.MaxSubject {
		result.Allowed = false
		result.Reasons = append(result.Reasons, "subject_too_long")
	}
	if !validPrefix(subject, rules.Prefix) {
		result.Allowed = false
		result.Reasons = append(result.Reasons, "subject_prefix")
	}
	for _, path := range commit.Files {
		if strings.Contains(path, ".git/hooks") || strings.HasSuffix(path, ".sh") {
			result.Allowed = false
			result.Reasons = append(result.Reasons, "script_execution_forbidden")
		}
	}
	return result
}

func validPrefix(subject string, prefixes []string) bool {
	if subject == "" || len(prefixes) == 0 {
		return false
	}
	for _, prefix := range prefixes {
		pattern := regexp.MustCompile("^" + regexp.QuoteMeta(prefix) + "\\([A-Z]+-[0-9]+\\): ")
		if pattern.MatchString(subject) {
			return true
		}
	}
	return false
}
