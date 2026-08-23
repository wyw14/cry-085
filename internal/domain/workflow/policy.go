package workflow

import (
	"errors"
	"regexp"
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
	return CandidateCommitCheck(commit, rules)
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
