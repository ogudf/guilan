package containers

import (
	"testing"
	"time"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// A removed world is not kept alive by its containers, even by the players it
// sends away.
func TestRemovedWorldForgotten(t *testing.T) {
	srv := server.New(server.Options{})
	if _, err := srv.NewWorld("spawn", world.NewFlat(8, 64)); err != nil {
		t.Fatal(err)
	}
	arena, err := srv.NewWorld("arena", world.NewFlat(8, 64))
	if err != nil {
		t.Fatal(err)
	}
	m := Attach(srv)
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Stop(protocol.T("fim"), 3*time.Second)
	p, err := srv.AddVirtualPlayer("Ana", nil, arena, protocol.At(0.5, 65, 0.5), protocol.Survival)
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(5 * time.Second); p.World() != arena; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("join")
		}
	}
	done := make(chan struct{})
	arena.Post(func() { m.room(arena); close(done) })
	<-done
	srv.RemoveWorld(arena)
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		_, kept := m.rooms.Load(arena)
		if !kept && p.World() != arena {
			break
		}
		if time.Now().After(end) {
			t.Fatal("kept", kept)
		}
	}
	time.Sleep(200 * time.Millisecond)
	if _, kept := m.rooms.Load(arena); kept {
		t.Fatal("recreated")
	}
}
