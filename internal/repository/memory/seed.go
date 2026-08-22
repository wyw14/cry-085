package memory

import (
	"github.com/wyw14/cry-085/internal/domain/access"
	"github.com/wyw14/cry-085/internal/domain/repository"
	"github.com/wyw14/cry-085/internal/domain/workflow"
	"time"
)

func (s *Store) Seed() {
	s.WithLock(func() {
		org, _ := access.NewOrganization("org-demo", "Platform Engineering", "user-owner")
		_ = org.AddMember("user-admin", access.RoleAdmin)
		_ = org.AddMember("user-reviewer", access.RoleWriter)
		s.Organizations[org.ID] = org
		tmpl := workflow.Template{ID: "tpl-github", Name: "GitHub Flow", Kind: workflow.GitHubFlow, Version: 1, Protected: map[string]bool{"main": true}, BranchTypes: map[string]workflow.BranchRule{"feature": {Prefix: "feature/", Source: []string{"main"}}, "hotfix": {Prefix: "hotfix/", Source: []string{"main"}}}, CommitRules: workflow.CommitRules{RequireSigned: true, Prefix: []string{"feat", "fix", "chore"}, MaxSubject: 72}, RequiredChecks: []string{"unit", "policy"}, PublishedAt: time.Now().UTC()}
		s.Templates[tmpl.ID] = tmpl
		s.Repositories["repo-demo"] = repository.Repository{ID: "repo-demo", OrganizationID: org.ID, Name: "workflow-demo", DefaultBranch: "main", Protected: map[string]bool{"main": true}, Connected: true, Version: 1}
	})
}
