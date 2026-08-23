package report

import (
	"sort"
	"strings"
	"time"
)

type AuditFilter struct {
	Actor  string
	Action string
	From   time.Time
	To     time.Time
}

type AuditEvent struct {
	Actor  string
	Action string
	At     time.Time
}

func (f AuditFilter) Match(event AuditEvent) bool {
	if f.Actor != "" && event.Actor != f.Actor {
		return false
	}
	if f.Action != "" && event.Action != f.Action {
		return false
	}
	if !f.From.IsZero() && event.At.Before(f.From) {
		return false
	}
	if !f.To.IsZero() && event.At.After(f.To) {
		return false
	}
	return true
}

func FilterAudits(events []AuditEvent, filter AuditFilter) []AuditEvent {
	out := make([]AuditEvent, 0, len(events))
	for _, event := range events {
		if filter.Match(event) {
			out = append(out, event)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}

func Finding(code, message string) FindingItem {
	return FindingItem{Code: strings.TrimSpace(code), Message: strings.TrimSpace(message)}
}

type FindingItem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
