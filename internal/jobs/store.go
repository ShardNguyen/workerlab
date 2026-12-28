package jobs

// Store keeps results in memory. Many goroutines use it at once.
type Store struct {
	// TODO(ex2): a sync.RWMutex and a map[string]Record.
}

func NewStore() *Store {
	// TODO(ex2): create the map. Writing to a nil map panics.
	return &Store{}
}

// Put adds or replaces a record.
func (s *Store) Put(r Record) {
	// TODO(ex2)
}

// Get returns the record and whether it exists.
func (s *Store) Get(id string) (Record, bool) {
	// TODO(ex2): which lock do readers take?
	return Record{}, false
}

// Delete removes a record.
func (s *Store) Delete(id string) {
	// TODO(ex2)
}
