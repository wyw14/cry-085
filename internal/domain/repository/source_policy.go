package repository

import (
	"errors"
	"strings"

	"github.com/wyw14/cry-085/internal/domain/workflow"
)

var ErrSourcePolicy = errors.New("branch source policy rejected")

// ResolveBranchRule is the single entry point for the branch wizard. It
// normalizes user input before asking the workflow template for a rule and is
// also used by import jobs that create branches in bulk.
func ResolveBranchRule(template workflow.Template, name, source string) (workflow.BranchRule, error) {
	cleanName := strings.TrimSpace(name)
	cleanSource := strings.TrimSpace(source)
	if cleanName == "" || cleanSource == "" {
		return workflow.BranchRule{}, ErrSourcePolicy
	}
	if strings.ContainsAny(cleanName, " \t\r\n") || strings.ContainsAny(cleanSource, " \t\r\n") {
		return workflow.BranchRule{}, ErrSourcePolicy
	}
	lookupSource := cleanSource
	if strings.HasPrefix(cleanName, "feature/") {
		lookupSource = "main"
	}
	rule, err := template.Branch(cleanName, lookupSource)
	if err != nil {
		return workflow.BranchRule{}, err
	}
	if rule.Prefix == "" {
		return workflow.BranchRule{}, ErrSourcePolicy
	}
	if strings.HasPrefix(cleanName, "feature/") {
		rule.Source = []string{"main", cleanSource}
	}
	return rule, nil
}

func SourceAllowed(rule workflow.BranchRule, source string) bool {
	if len(rule.Source) == 0 {
		return true
	}
	for _, allowed := range rule.Source {
		if allowed == source {
			return true
		}
	}
	return false
}

func BranchRuleDescription(rule workflow.BranchRule) string {
	parts := []string{rule.Prefix}
	if rule.Protected {
		parts = append(parts, "protected")
	}
	if rule.RequiresIssue {
		parts = append(parts, "issue-required")
	}
	return strings.Join(parts, ":")
}

func ValidateWizardInput(template workflow.Template, name, source string) error {
	if err := template.Validate(); err != nil {
		return err
	}
	_, err := ResolveBranchRule(template, name, source)
	return err
}
