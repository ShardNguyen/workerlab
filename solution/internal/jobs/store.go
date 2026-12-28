package jobs

import "sync"

// Store keeps results in memory. Many goroutines use it at once.
type Store struct {
	mu sync.RWMutex
	m  map[string]Record
}

func NewStore() *Store {
	return &Store{m: make(map[string]Record)}
}

// Put adds or replaces a record.
func (s *Store) Put(r Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[r.ID] = r
}

// Get returns the record and whether it exists.
func (s *Store) Get(id string) (Record, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.m[id]
	return r, ok
}

// Delete removes a record.
func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, id)
}
