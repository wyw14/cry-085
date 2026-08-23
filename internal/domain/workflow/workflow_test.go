package workflow

import (
	"errors"
	"testing"
)

func demoTemplate() Template {
	return Template{ID: "tpl", Name: "GitHub", Kind: GitHubFlow, Version: 1, BranchTypes: map[string]BranchRule{"feature": {Prefix: "feature/", Source: []string{"main"}}}, CommitRules: CommitRules{RequireSigned: true, Prefix: []string{"feat"}, MaxSubject: 72}}
}
func TestBranchStateMachineProtectsMain(t *testing.T) {
	state, err := NextBranchState(BranchDraft, "direct_write", true)
	if !errors.Is(err, ErrInvalidTransition) || state != BranchDraft {
		t.Fatalf("unexpected protected result: %v %s", err, state)
	}
	state, err = NextBranchState(BranchDraft, "validate", false)
	if err != nil || state != BranchReady {
		t.Fatal(err)
	}
}
func TestCommitPolicyRequiresSignatureAndPrefix(t *testing.T) {
	result := CheckCommit(Commit{Subject: "bad message", Signed: false, Files: []string{"README.md"}}, demoTemplate().CommitRules)
	if result.Allowed || len(result.Reasons) != 2 {
		t.Fatalf("unexpected policy result: %#v", result)
	}
}
func TestTemplateBranchSourceConstraint(t *testing.T) {
	if _, err := demoTemplate().Branch("feature/one", "release"); !errors.Is(err, ErrInvalidBranch) {
		t.Fatal(err)
	}
}
