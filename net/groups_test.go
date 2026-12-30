package mcnet

import (
	"testing"
	"time"

	"github.com/ogudf/guilan/protocol"
)

func TestSchedulerGroups(t *testing.T) {
	sc := &scheduler{log: quiet()}
	var l []*Session
	for range GroupSize + 1 {
		s, _, _ := testSession(t)
		sc.assign(s, false)
		l = append(l, s)
	}
	lone, _, _ := testSession(t)
	sc.assign(lone, true)
	l = append(l, lone)
	if st := sc.stats(); st != (ThreadStats{Groups: 2, Isolated: 1, Sessions: GroupSize + 2}) {
		t.Fatalf("%+v", st)
	}
	for _, s := range l {
		s.Close()
		select {
		case <-s.detached:
		case <-time.After(3 * time.Second):
			t.Fatal("not dropped")
		}
	}
	for end := time.Now().Add(3 * time.Second); sc.stats() != (ThreadStats{}); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("threads kept: %+v", sc.stats())
		}
	}
}

// The budgets, on a group that is not running.
func TestAccountAbuse(t *testing.T) {
	sc := &scheduler{log: quiet()}
	s, _, r := testSession(t)
	g := &group{sched: sc, wakeup: make(chan struct{}, 1), members: []*Session{s}, count: 1}
	if g.account(s) {
		t.Fatal("a quiet session moved")
	}
	s.use.since = time.Time{}
	s.inPackets.Store(softPackets + 1)
	if !g.account(s) || !s.Isolated() || !r.isolated.Load() || g.count != 0 {
		t.Fatal("not isolated")
	}
	s.Close()
	<-s.detached

	s, _, _ = testSession(t)
	g = &group{sched: sc, members: []*Session{s}, count: 1}
	s.use.offences = maxOffences
	s.penalty.Store(softPenalty + 1)
	g.account(s)
	select {
	case <-s.Done():
	default:
		t.Fatal("repeated abuse not disconnected")
	}
}

func TestEncodeDecode(t *testing.T) {
	s, _, r := testSession(t)
	g := &group{sched: &scheduler{log: quiet()}, members: []*Session{s}}
	s.raw <- []byte("a")
	s.raw <- []byte("b")
	r.full.Store(true)
	g.decode(s)
	if s.pending == nil || len(s.raw) != 1 {
		t.Fatal("a full queue must hold the packet")
	}
	r.full.Store(false)
	g.decode(s)
	if s.pending != nil || r.got.Load() != 2 {
		t.Fatal(r.got.Load())
	}
	s.out <- &protocol.KeepAlive{ID: 1}
	s.out <- closeAfter{}
	g.encode(s)
	if b := <-s.wire; len(b) == 0 || !s.finishing {
		t.Fatal("not flushed")
	}
	if _, open := <-s.wire; open {
		t.Fatal("wire not closed")
	}
}
