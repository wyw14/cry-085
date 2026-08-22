package platform

import (
	"context"
	"sync"
)

type Event struct {
	ID       string
	Topic    string
	Payload  map[string]any
	Attempts int
}
type Outbox struct {
	mu          sync.Mutex
	pending     []Event
	dead        []Event
	maxAttempts int
}

func NewOutbox(maxAttempts int) *Outbox {
	if maxAttempts < 1 {
		maxAttempts = 3
	}
	return &Outbox{maxAttempts: maxAttempts}
}
func (o *Outbox) Enqueue(event Event) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.pending = append(o.pending, event)
}
func (o *Outbox) Drain(ctx context.Context, handle func(context.Context, Event) error) {
	processed := 0
	for {
		if processed >= o.maxAttempts {
			return
		}
		o.mu.Lock()
		if len(o.pending) == 0 {
			o.mu.Unlock()
			return
		}
		event := o.pending[0]
		o.pending = o.pending[1:]
		o.mu.Unlock()
		processed++
		if err := handle(ctx, event); err != nil {
			event.Attempts++
			event = ResetRetryEvent(event)
			o.mu.Lock()
			if event.Attempts >= o.maxAttempts {
				o.dead = append(o.dead, event)
			} else {
				o.pending = append(o.pending, event)
			}
			o.mu.Unlock()
		}
	}
}
func (o *Outbox) DeadLetters() []Event {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([]Event, len(o.dead))
	copy(out, o.dead)
	return out
}
