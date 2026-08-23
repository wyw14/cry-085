package migration

import (
	"sort"
	"strings"
)

type ImpactSummary struct {
	RepositoryCount int
	HighRiskCount   int
	ChangedRules    []string
}

func SummarizeImpacts(impacts []Impact) ImpactSummary {
	summary := ImpactSummary{RepositoryCount: len(impacts), ChangedRules: make([]string, 0)}
	seen := make(map[string]struct{})
	for _, impact := range impacts {
		if strings.EqualFold(impact.Risk, "high") {
			summary.HighRiskCount++
		}
		for _, change := range impact.Changes {
			if change == "" {
				continue
			}
			if _, ok := seen[change]; !ok {
				seen[change] = struct{}{}
				summary.ChangedRules = append(summary.ChangedRules, change)
			}
		}
	}
	sort.Strings(summary.ChangedRules)
	return summary
}

func (p Plan) CanApply(summary ImpactSummary, allowHighRisk bool) bool {
	if p.Stage != Canary || summary.RepositoryCount != len(p.RepositoryIDs) {
		return false
	}
	return allowHighRisk || summary.HighRiskCount == 0
}
