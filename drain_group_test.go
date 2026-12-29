package guilan_test

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

// A deploy transfers who can be transferred and waits for the others, who keep
// playing and moving between the servers of the old process.
func TestDrainGroup(t *testing.T) {
	g := guilan.NewGroup()
	start := func(name, transfer string) *guilan.Host {
		h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Group: g, Name: name, TransferAddr: transfer,
			Net:   func() mcnet.Options { return mcnet.Options{CompressionThreshold: -1} },
			Links: []guilan.Link{{Command: "outro", To: "outro"}},
			Setup: func(s *server.Server) error {
				_, err := s.NewWorld(name, world.NewFlat(8, 64))
				return err
			}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { g.Shutdown(); h.Stop(protocol.T("fim"), 2*time.Second) })
		return h
	}
	a, b := start("um", "10.1.2.3:4000"), start("outro", "")
	_, p, err := net.SplitHostPort(a.Addr())
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(p)

	old, err := testbot.Dial(a.Addr(), testbot.Options{Name: "Velho"}) // 1.17.1
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	if err := old.Spawned(); err != nil {
		t.Fatal(err)
	}
	fresh := dial(t, port, "Novo", 2) // 1.21
	defer fresh.c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	drained := make(chan struct{}, 2)
	for _, h := range []*guilan.Host{a, b} {
		go func() { h.Drain(ctx, nil); drained <- struct{}{} }()
	}
	r := fresh.until(t, 0x73)
	if host, to := r.String(255), r.VarInt(); host != "10.1.2.3" || to != 4000 {
		t.Fatal("transfer to", host, to)
	}
	fresh.c.Close()
	old.Chat("/outro")
	old.Wait(2*time.Second, func() bool { return old.Kicked != "" })
	if old.Kicked != "" || b.Server.Player("Velho") == nil {
		t.Fatal("the old client should still play and move; kicked=", old.Kicked)
	}
	select {
	case <-drained:
		t.Fatal("drained with somebody still connected")
	default:
	}
	old.Close()
	for range 2 {
		select {
		case <-drained:
		case <-time.After(10 * time.Second):
			t.Fatal("drain did not finish")
		}
	}
}
