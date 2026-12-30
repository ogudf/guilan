package server

import (
	"context"
	"io"
	"log/slog"
	"net/netip"
	"slices"
	"testing"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// The tests of this package run a stopped server by hand: no goroutines, so
// each step happens when it is called.

type recLink struct {
	got      []protocol.Packet
	kicked   []string
	protocol int32
	onKick   func()
}

func (l *recLink) Send(pk protocol.Packet) bool { l.got = append(l.got, pk); return true }
func (l *recLink) Kick(r protocol.Text) {
	l.kicked = append(l.kicked, r.Plain())
	if l.onKick != nil {
		l.onKick()
	}
}
func (l *recLink) IP() netip.Addr  { return netip.MustParseAddr("10.0.0.1") }
func (l *recLink) Protocol() int32 { return l.protocol }

// sent lists the packets of one kind the client got.
func sent[T protocol.Packet](l *recLink) (out []T) {
	for _, pk := range l.got {
		if v, ok := pk.(T); ok {
			out = append(out, v)
		}
	}
	return out
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func stopped(t *testing.T, opt Options) (*Server, *World) {
	t.Helper()
	opt.Log, opt.ViewDistance = quiet(), 2
	s := New(opt)
	w, err := s.NewWorld("spawn", world.NewFlat(8, 64))
	if err != nil {
		t.Fatal(err)
	}
	return s, w
}

// add puts a player in w with a client that records.
func add(w *World, name string) (*Player, *recLink) {
	l := &recLink{protocol: 767}
	p := newPlayer(w.s, l, mcnet.Profile{Name: name, UUID: protocol.OfflineUUID(name)}, func() {})
	w.s.register(p)
	online := append(slices.Clone(w.s.Players()), p)
	w.s.online.Store(&online)
	p.setOwner(w)
	p.entered = true
	p.gamemode.Store(int32(protocol.Survival))
	w.arrive(p, w.Blocks.Spawn, true)
	l.got = nil
	return p, l
}

// drain runs what was posted to an actor that is not running.
func drain(a *actor) {
	for {
		a.mu.Lock()
		jobs := a.queue
		a.queue = nil
		a.mu.Unlock()
		if len(jobs) == 0 {
			return
		}
		for _, j := range jobs {
			j()
		}
	}
}

func TestServerNames(t *testing.T) {
	claimed := map[string]bool{"Taken": true}
	s, _ := stopped(t, Options{ReservedNames: []string{"Root"}, Claim: func(n string) (func(), bool) {
		if claimed[n] {
			return nil, false
		}
		claimed[n] = true
		return func() { delete(claimed, n) }, true
	}})
	for _, n := range []string{"root", "Taken"} {
		if _, ok := s.ReserveName(n); ok {
			t.Error("reserved", n)
		}
	}
	release, ok := s.ReserveName("Ana")
	if !ok {
		t.Fatal("free name refused")
	}
	if _, ok := s.ReserveName("ANA"); ok {
		t.Fatal("same name twice")
	}
	release()
	release()
	if claimed["Ana"] {
		t.Fatal("claim kept")
	}
}

func TestServerWorlds(t *testing.T) {
	s, def := stopped(t, Options{})
	other, err := s.NewWorld("arena", world.New())
	if err != nil || other.Name() != "guilan:arena" || s.DefaultWorld() != def {
		t.Fatal(err)
	}
	if _, err := s.NewWorld("guilan:arena", world.New()); err == nil {
		t.Fatal("duplicate name")
	}
	removed := 0
	s.Hooks.WorldRemoved = append(s.Hooks.WorldRemoved, func(*World) { removed++ })
	p, _ := add(other, "Ana")
	s.RemoveWorld(def) // ignored
	s.RemoveWorld(other)
	drain(other.actor)
	drain(def.actor)
	if removed != 1 || p.World() != def || len(s.worldList()) != 1 {
		t.Fatal("players not sent home", removed, p.World().Name())
	}
}

func TestServerPlayersAndStatus(t *testing.T) {
	s, w := stopped(t, Options{})
	_, a := add(w, "Ana")
	_, b := add(w, "Bia")
	if s.Player("ana") == nil || s.Player("nobody") != nil {
		t.Fatal("lookup by name")
	}
	s.Broadcast(protocol.T("oi"))
	if len(sent[*protocol.Chat](a)) != 1 || len(sent[*protocol.Chat](b)) != 1 {
		t.Fatal("broadcast")
	}
	if st := s.Status(); st.Online != 2 || len(st.Sample) != 2 {
		t.Fatalf("%+v", st)
	}
	s.opt.HideSample = true
	if st := s.Status(); st.Sample != nil {
		t.Fatal("sample not hidden")
	}
}

func TestServerStartStopAsync(t *testing.T) {
	s, _ := stopped(t, Options{})
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan context.Context, 1)
	s.Async(func(ctx context.Context) { panic("contained") })
	if !s.Async(func(ctx context.Context) { done <- ctx }) {
		t.Fatal("pool refused")
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("job did not run")
	}
	s.Stop(protocol.T("fim"), time.Second)
	s.Stop(protocol.T("fim"), time.Second)
	if s.Context().Err() == nil || s.Post(func() {}) {
		t.Fatal("still running")
	}
	if _, err := s.NewWorld("late", world.New()); err == nil {
		t.Fatal("world on a stopped server")
	}
}
