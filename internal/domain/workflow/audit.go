package workflow

import "time"

type AuditEvent struct {
	ID         string
	Actor      string
	Source     string
	Action     string
	Before     map[string]any
	After      map[string]any
	Reason     string
	OccurredAt time.Time
}

func NewAudit(id, actor, source, action, reason string, before, after map[string]any, at time.Time) AuditEvent {
	return AuditEvent{ID: id, Actor: actor, Source: source, Action: action, Reason: reason, Before: clone(before), After: clone(after), OccurredAt: at.UTC()}
}

func clone(input map[string]any) map[string]any {
	output := make(map[string]any, len(input))
	for key, value := range input {
		output[key] = value
	}
	return output
}
