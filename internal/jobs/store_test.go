package jobs

import (
	"strconv"
	"sync"
	"testing"
)

func TestEx2_PutGetDelete(t *testing.T) {
	s := NewStore()
	if _, ok := s.Get("1"); ok {
		t.Fatal("empty store should not find anything")
	}
	s.Put(Record{ID: "1", Status: Queued})
	s.Put(Record{ID: "1", Status: Done})
	if r, ok := s.Get("1"); !ok || r.Status != Done {
		t.Fatalf("got %+v, %v", r, ok)
	}
	s.Delete("1")
	if _, ok := s.Get("1"); ok {
		t.Fatal("record should be gone")
	}
}

// Run with -race. Without the lock this test crashes or reports a data race.
func TestEx2_Concurrent(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				s.Put(Record{ID: id, Status: Running})
				s.Get(id)
			}
		}(strconv.Itoa(i))
	}
	wg.Wait()
	if _, ok := s.Get("99"); !ok {
		t.Fatal("record 99 is missing")
	}
}
