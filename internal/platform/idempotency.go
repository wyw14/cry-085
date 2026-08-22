package platform

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrIdempotencyKey = errors.New("idempotency key is invalid")

type IdempotencyRecord struct {
	Key         string
	RequestHash string
	Response    []byte
	CreatedAt   time.Time
}

type IdempotencyStore struct {
	mu     sync.Mutex
	values map[string]IdempotencyRecord
	maxAge time.Duration
}

func NewIdempotencyStore(maxAge time.Duration) *IdempotencyStore {
	if maxAge <= 0 {
		maxAge = 24 * time.Hour
	}
	return &IdempotencyStore{values: make(map[string]IdempotencyRecord), maxAge: maxAge}
}

func (s *IdempotencyStore) Lookup(ctx context.Context, key, requestHash string, now time.Time) ([]byte, bool, error) {
	if err := contextErr(ctx); err != nil {
		return nil, false, err
	}
	if key == "" || requestHash == "" {
		return nil, false, ErrIdempotencyKey
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.values[key]
	if !ok || now.Sub(record.CreatedAt) > s.maxAge {
		return nil, false, nil
	}
	if record.RequestHash != requestHash {
		return nil, false, ErrIdempotencyKey
	}
	return append([]byte(nil), record.Response...), true, nil
}

func (s *IdempotencyStore) Save(ctx context.Context, key, requestHash string, response []byte, now time.Time) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	if key == "" || requestHash == "" {
		return ErrIdempotencyKey
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = IdempotencyRecord{Key: key, RequestHash: requestHash, Response: append([]byte(nil), response...), CreatedAt: now.UTC()}
	return nil
}

func contextErr(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
