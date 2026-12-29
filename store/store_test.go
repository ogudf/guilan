package store

import (
	"errors"
	"sync"
	"testing"
	"time"
)

type flaky struct {
	mu    sync.Mutex
	down  bool
	puts  int
	saved map[string]int
}

func (f *flaky) Get(k string) (int, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.saved[k]
	return v, ok, nil
}

func (f *flaky) Put(k string, v int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return errors.New("down")
	}
	f.puts++
	f.saved[k] = v
	return nil
}

func (f *flaky) set(down bool) { f.mu.Lock(); f.down = down; f.mu.Unlock() }

func TestRetriesAndSkipsUnchanged(t *testing.T) {
	f := &flaky{down: true, saved: map[string]int{}}
	s := open[int](f, nil, 10*time.Millisecond)
	s.Save("a", 1)
	s.Save("a", 2)
	if s.Flush() {
		t.Fatal("flushed with the database down")
	}
	if v, ok, err := s.Load("a"); v != 2 || !ok || err != nil {
		t.Fatal("queued record not read back", v, ok, err)
	}
	f.set(false)
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if v, ok, _ := f.Get("a"); ok && v == 2 {
			break
		}
		if time.Now().After(end) {
			t.Fatal("never retried")
		}
	}
	s.Save("a", 2)
	s.Close()
	if f.puts != 1 {
		t.Fatal("puts:", f.puts)
	}
}
