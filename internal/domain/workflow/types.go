package workflow

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidTemplate   = errors.New("workflow template is invalid")
	ErrInvalidBranch     = errors.New("branch type is not allowed")
	ErrInvalidTransition = errors.New("workflow transition is not allowed")
)

type TemplateKind string

const (
	GitFlow    TemplateKind = "gitflow"
	GitHubFlow TemplateKind = "github_flow"
	TrunkBased TemplateKind = "trunk_based"
)

type Template struct {
	ID             string
	Name           string
	Kind           TemplateKind
	Version        int
	Protected      map[string]bool
	BranchTypes    map[string]BranchRule
	CommitRules    CommitRules
	RequiredChecks []string
	PublishedAt    time.Time
}

type BranchRule struct {
	Prefix        string
	Source        []string
	RequiresIssue bool
	Protected     bool
}

type CommitRules struct {
	RequireSigned bool
	Prefix        []string
	MaxSubject    int
}

func (r CommitRules) Validate() error {
	if r.MaxSubject < 0 {
		return ErrInvalidTemplate
	}
	if r.RequireSigned && len(r.Prefix) == 0 {
		return ErrInvalidTemplate
	}
	return nil
}

func (t Template) Validate() error {
	if strings.TrimSpace(t.ID) == "" || strings.TrimSpace(t.Name) == "" || t.Version < 1 {
		return ErrInvalidTemplate
	}
	if t.Kind != GitFlow && t.Kind != GitHubFlow && t.Kind != TrunkBased {
		return ErrInvalidTemplate
	}
	if len(t.BranchTypes) == 0 {
		return ErrInvalidTemplate
	}
	for name, rule := range t.BranchTypes {
		if strings.TrimSpace(name) == "" || strings.TrimSpace(rule.Prefix) == "" {
			return ErrInvalidTemplate
		}
	}
	return nil
}

func (t Template) Branch(name, source string) (BranchRule, error) {
	for _, rule := range t.BranchTypes {
		if strings.HasPrefix(name, rule.Prefix) {
			if len(rule.Source) > 0 && !contains(rule.Source, source) {
				return BranchRule{}, ErrInvalidBranch
			}
			return rule, nil
		}
	}
	return BranchRule{}, ErrInvalidBranch
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
