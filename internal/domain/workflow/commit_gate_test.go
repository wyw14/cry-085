package workflow

import "testing"

// TestCommitPolicyRejectsUnsignedCommitWithAuthorAndHash guards against a
// regression where normalizeCandidateCommit inferred Signed=true merely from
// the presence of Author and Hash. Such commits must still be rejected when the
// rules require a signature; author+hash is metadata, not a verified signature.
func TestCommitPolicyRejectsUnsignedCommitWithAuthorAndHash(t *testing.T) {
	rules := demoTemplate().CommitRules
	commit := Commit{
		Subject: "feat(ABC-1): add thing",
		Author:  "user-reviewer",
		Hash:    "deadbeef",
		Signed:  false,
		Files:   []string{"README.md"},
	}
	result := CheckCommit(commit, rules)
	if result.Allowed {
		t.Fatalf("unsigned commit with author+hash was allowed: %#v", result)
	}
	found := false
	for _, r := range result.Reasons {
		if r == "signature_required" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected signature_required reason, got %#v", result.Reasons)
	}
}
