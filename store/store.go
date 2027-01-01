// Package store keeps what a game saves of each player: writes happen on a
// goroutine of their own, are retried until the database takes them, and what
// could not be written when closing goes to the log.
package store

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"
)

// Backend is where records live; Gorm is the usual one.
type Backend[T any] interface {
	// Get reads a record; found is false for one never written.
	Get(key string) (v T, found bool, err error)
	Put(key string, v T) error
}

// Store queues the writes of a Backend. Its methods may be called from any
// goroutine.
type Store[T any] struct {
	backend Backend[T]
	log     *slog.Logger
	retry   time.Duration

	mu     sync.Mutex
	queue  map[string]T
	last   map[string][]byte // what was last read or queued, to skip no-ops
	closed bool

	flushing sync.Mutex   // one batch at a time
	writing  sync.RWMutex // held to write one record; shared by loads
	signal   chan struct{}
	quit     chan struct{}
	done     sync.WaitGroup
}

// Open starts a store. log nil is the default one.
func Open[T any](b Backend[T], log *slog.Logger) *Store[T] {
	return open(b, log, 2*time.Second)
}

func open[T any](b Backend[T], log *slog.Logger, retry time.Duration) *Store[T] {
	if log == nil {
		log = slog.Default()
	}
	s := &Store[T]{backend: b, log: log, retry: retry, queue: map[string]T{}, last: map[string][]byte{},
		signal: make(chan struct{}, 1), quit: make(chan struct{})}
	s.done.Add(1)
	go s.run()
	return s
}

// Save queues v, unless it is what was last saved. The store keeps v: do not
// change its slices or maps afterwards, build new ones.
func (s *Store[T]) Save(key string, v T) {
	b, err := json.Marshal(v)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		s.log.Error("store: saved after close", "key", key, "record", string(b))
		return
	}
	if old, ok := s.last[key]; ok && err == nil && bytes.Equal(old, b) {
		return
	}
	s.last[key], s.queue[key] = b, v
	select {
	case s.signal <- struct{}{}:
	default:
	}
}

// Load reads a record, preferring one still waiting to be written. It blocks:
// call it through Player.Async or Server.Async.
func (s *Store[T]) Load(key string) (v T, found bool, err error) {
	// Holding writing keeps a record from being between the queue and the
	// database. Loads do not wait for one another.
	s.writing.RLock()
	defer s.writing.RUnlock()
	s.mu.Lock()
	v, found = s.queue[key]
	s.mu.Unlock()
	if found {
		return v, true, nil
	}
	v, found, err = s.backend.Get(key)
	if err == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, saved := s.queue[key]; saved {
			// Saved while reading: last already describes the newer record.
		} else if found {
			s.last[key], _ = json.Marshal(v)
		} else {
			delete(s.last, key)
		}
	}
	return v, found, err
}

// Flush tries to write the queue now and reports whether nothing is left.
func (s *Store[T]) Flush() bool {
	s.flushing.Lock()
	defer s.flushing.Unlock()
	s.mu.Lock()
	keys := slices.Collect(maps.Keys(s.queue))
	s.mu.Unlock()
	ok := true
	for _, key := range keys {
		ok = s.write(key) && ok
	}
	return ok
}

// write takes one record off the queue and stores it, putting it back if the
// database refuses. Loads get in between two records, not after a whole batch.
func (s *Store[T]) write(key string) bool {
	s.writing.Lock()
	defer s.writing.Unlock()
	s.mu.Lock()
	v, queued := s.queue[key]
	delete(s.queue, key)
	s.mu.Unlock()
	if !queued {
		return true
	}
	err := s.backend.Put(key, v)
	if err == nil {
		return true
	}
	s.log.Error("store: save, will try again", "key", key, "err", err)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, newer := s.queue[key]; !newer {
		s.queue[key] = v
	}
	return false
}

func (s *Store[T]) run() {
	defer s.done.Done()
	tick := time.NewTicker(s.retry)
	defer tick.Stop()
	for {
		select {
		case <-s.signal:
		case <-tick.C:
		case <-s.quit:
			return
		}
		s.Flush()
	}
}

// Close writes what is left, giving the database a few tries.
func (s *Store[T]) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.mu.Unlock()
	close(s.quit)
	s.done.Wait()
	for i := range 10 {
		if s.Flush() {
			return
		}
		if i < 9 {
			time.Sleep(s.retry / 2)
		}
	}
	// No database: at least keep them recoverable by hand.
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, v := range s.queue {
		b, _ := json.Marshal(v)
		s.log.Error("store: record not saved", "key", key, "record", string(b))
	}
}
