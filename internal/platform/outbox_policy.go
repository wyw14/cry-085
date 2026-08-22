package platform

import (
	"context"
	"errors"
	"strings"
	"time"
)

var ErrOutboxEvent = errors.New("outbox event is invalid")

type RetryPolicy struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
}

func (p RetryPolicy) Validate() error {
	if p.MaxAttempts < 1 || p.BaseDelay <= 0 || p.MaxDelay < p.BaseDelay {
		return ErrOutboxEvent
	}
	return nil
}

func RetryDelay(policy RetryPolicy, attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	delay := policy.BaseDelay
	for i := 1; i < attempts; i++ {
		delay *= 2
		if delay >= policy.MaxDelay {
			return policy.MaxDelay
		}
	}
	return delay
}

func ResetRetryEvent(event Event) Event {
	if event.Attempts > 0 {
		event.Attempts = 0
	}
	return event
}

func ValidateEvent(event Event) error {
	if strings.TrimSpace(event.ID) == "" || strings.TrimSpace(event.Topic) == "" {
		return ErrOutboxEvent
	}
	return nil
}

func DrainOne(ctx context.Context, event Event, handle func(context.Context, Event) error) (Event, error) {
	if err := ValidateEvent(event); err != nil {
		return event, err
	}
	if err := handle(ctx, event); err != nil {
		event.Attempts++
		return event, err
	}
	return event, nil
}

func IsDeadLetter(event Event, maxAttempts int) bool {
	return maxAttempts > 0 && event.Attempts >= maxAttempts
}

func TopicKey(event Event) string {
	return strings.TrimSpace(event.Topic) + ":" + strings.TrimSpace(event.ID)
}
