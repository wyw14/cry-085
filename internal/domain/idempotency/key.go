package idempotency

import (
	"errors"
	"sync"
)

var ErrReplay = errors.New("idempotency key replay has a different payload")

type Entry struct {
	Key         string
	Fingerprint string
	Response    any
}
type Store struct {
	mu      sync.Mutex
	entries map[string]Entry
}

func New() *Store { return &Store{entries: map[string]Entry{}} }
func (s *Store) Begin(key, fingerprint string) (Entry, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key == "" || fingerprint == "" {
		return Entry{}, false, ErrReplay
	}
	if old, ok := s.entries[key]; ok {
		if old.Fingerprint != fingerprint {
			return Entry{}, false, ErrReplay
		}
		return old, true, nil
	}
	entry := Entry{Key: key, Fingerprint: fingerprint}
	s.entries[key] = entry
	return entry, false, nil
}
func (s *Store) Complete(key string, response any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entries[key]
	entry.Response = response
	s.entries[key] = entry
}
