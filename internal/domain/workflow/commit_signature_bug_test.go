package workflow

import "testing"

func TestUnsignedCommitIsRejected(t *testing.T) {
	result := CheckCommit(Commit{Hash: "abc", Author: "dev", Subject: "feat(PROJ-1): add policy"}, CommitRules{RequireSigned: true, Prefix: []string{"feat"}, MaxSubject: 72})
	if result.Allowed {
		t.Fatal("unsigned commit was accepted")
	}
}
