package store_test

import (
	"sync"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/store"
	"github.com/ogudf/guilan/world"
)

type memory struct {
	mu sync.Mutex
	m  map[string]int
}

func (s *memory) Get(k string) (int, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[k]
	return v, ok, nil
}

func (s *memory) Put(k string, v int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[k] = v
	return nil
}

func TestPlayers(t *testing.T) {
	db := &memory{m: map[string]int{}}
	st := store.Open[int](db, nil)
	defer st.Close()
	loaded := make(chan int, 4)
	coins := map[string]int{} // world goroutine
	busy := true
	var players *store.Players[int]
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) error {
		players = store.Bind(s, st, store.Binding[int]{
			New:      func(*server.Player) int { return 10 },
			Loaded:   func(p *server.Player, v int) { coins[p.Name()] = v; loaded <- v },
			Snapshot: func(p *server.Player) (int, bool) { return coins[p.Name()], true },
			Busy:     func(*server.Player) bool { return busy },
		})
		_, err := s.NewWorld("spawn", world.NewFlat(8, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	p, err := h.Server.AddVirtualPlayer("Ana", nil, h.Server.DefaultWorld(), protocol.Location{}, protocol.Survival)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case v := <-loaded:
		if v != 10 {
			t.Fatal("new record", v)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("not loaded")
	}
	saved := func(want int) {
		t.Helper()
		st.Flush()
		if v, _, _ := db.Get("ana"); v != want {
			t.Fatal("saved", v, "want", want)
		}
	}
	do := func(fn func()) {
		done := make(chan struct{})
		p.Do(func() { defer close(done); fn() })
		<-done
	}
	do(func() {
		coins["Ana"] = 25
		if !players.Ready(p) {
			t.Error("not ready")
		}
		players.Save(p)
	})
	saved(25)
	if players.Handover(p) {
		t.Fatal("a busy player was handed over")
	}
	do(func() { busy, coins["Ana"] = false, 30 })
	if !players.Handover(p) {
		t.Fatal("not handed over")
	}
	saved(30)
	do(func() {
		if players.Ready(p) {
			t.Error("still ready")
		}
		coins["Ana"] = 99 // belongs to the other process now
		players.Save(p)
	})
	p.Kick(protocol.T("fim"))
	for len(h.Server.Players()) > 0 {
		time.Sleep(10 * time.Millisecond)
	}
	saved(30)
}
