package server

import (
	"testing"

	mcnet "github.com/ogudf/guilan/net"
)

func TestSnapshot(t *testing.T) {
	s, w := stopped(t, Options{Threads: func() mcnet.ThreadStats { return mcnet.ThreadStats{Isolated: 3} }})
	p, _ := add(w, "Ana")
	p.SetInfo("zona", "a")
	got := s.Snapshot()
	p.SetInfo("zona", "b")
	if len(got.Players) != 1 || len(got.Worlds) != 1 || got.Threads.Isolated != 3 || got.TPS != TickRate {
		t.Fatalf("%+v", got)
	}
	i := got.Players[0]
	if i.Name != "Ana" || i.World != "guilan:spawn" || i.IP != "10.0.0.1" || i.Protocol != 767 || i.Info["zona"] != "a" {
		t.Fatalf("%+v", i)
	}
}
