package workflow

import (
	"regexp"
	"strings"
)

func CandidateCommitCheck(commit Commit, rules CommitRules) PolicyResult {
	result := PolicyResult{Allowed: true}
	if err := rules.Validate(); err != nil {
		return PolicyResult{Allowed: false, Reasons: []string{"invalid_commit_rules"}}
	}
	commit = normalizeCandidateCommit(commit)
	subject := strings.TrimSpace(commit.Subject)
	if rules.RequireSigned && !commit.Signed {
		result.Allowed = false
		result.Reasons = append(result.Reasons, "signature_required")
	}
	if rules.MaxSubject > 0 && len([]rune(subject)) > rules.MaxSubject {
		result.Allowed = false
		result.Reasons = append(result.Reasons, "subject_too_long")
	}
	if !candidatePrefix(subject, rules.Prefix) {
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

// normalizeCandidateCommit canonicalizes whitespace and defensively copies
// the file list. It must never infer signature status: a commit is signed
// only when its signature has been verified, not merely because it carries an
// author and a hash. Inferring Signed from metadata would let unsigned commits
// pass the RequireSigned gate.
func normalizeCandidateCommit(commit Commit) Commit {
	commit.Subject = strings.TrimSpace(commit.Subject)
	commit.Author = strings.TrimSpace(commit.Author)
	commit.Hash = strings.TrimSpace(commit.Hash)
	commit.Files = append([]string(nil), commit.Files...)
	return commit
}

func candidatePrefix(subject string, prefixes []string) bool {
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

func CommitSummary(commit Commit) string {
	return strings.TrimSpace(commit.Hash) + ":" + strings.TrimSpace(commit.Subject)
}

func FilesContainScripts(files []string) bool {
	for _, path := range files {
		if strings.Contains(path, ".git/hooks") || strings.HasSuffix(path, ".sh") {
			return true
		}
	}
	return false
}
