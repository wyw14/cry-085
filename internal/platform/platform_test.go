package platform

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Retry(ctx, 3, time.Millisecond, func(context.Context) error { return errors.New("retry") })
	if err != context.Canceled {
		t.Fatalf("got %v", err)
	}
}
func TestOutboxMovesRepeatedFailuresToDeadLetters(t *testing.T) {
	o := NewOutbox(2)
	o.Enqueue(Event{ID: "e", Topic: "audit"})
	o.Drain(context.Background(), func(context.Context, Event) error { return errors.New("down") })
	if len(o.DeadLetters()) != 1 {
		t.Fatal("event not dead-lettered")
	}
}
