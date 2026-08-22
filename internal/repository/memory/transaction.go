package memory

import "context"

type Tx struct {
	store     *Store
	committed bool
}

func (s *Store) Begin(ctx context.Context) (*Tx, error) {
	if err := s.Context(ctx); err != nil {
		return nil, err
	}
	s.mu.Lock()
	return &Tx{store: s}, nil
}
func (tx *Tx) Commit() {
	if !tx.committed {
		tx.committed = true
		tx.store.mu.Unlock()
	}
}
func (tx *Tx) Rollback() {
	if !tx.committed {
		tx.committed = true
		tx.store.mu.Unlock()
	}
}
