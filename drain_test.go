package guilan_test

import (
	"bufio"
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/auth"
	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

type cli struct {
	c  net.Conn
	br *bufio.Reader
}

func (c cli) send(id int32, body func(*protocol.Writer)) {
	var w protocol.Writer
	w.VarInt(id)
	if body != nil {
		body(&w)
	}
	mcnet.WriteFrame(c.c, w.B, -1)
}

func (c cli) until(t *testing.T, id int32) *protocol.Reader {
	for {
		b, err := mcnet.ReadFrame(c.br, -1, 1<<23)
		if err != nil {
			t.Fatal("waiting for packet", id, err)
		}
		r := &protocol.Reader{B: b}
		if r.VarInt() == id {
			return r
		}
	}
}

func dial(t *testing.T, port int, name string, next int32) cli {
	n, err := net.Dial("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		t.Fatal(err)
	}
	n.SetDeadline(time.Now().Add(15 * time.Second))
	c := cli{n, bufio.NewReader(n)}
	c.send(0, func(w *protocol.Writer) {
		w.VarInt(767)
		w.String("127.0.0.1")
		w.Bytes([]byte{byte(port >> 8), byte(port)})
		w.VarInt(next)
	})
	c.send(0, func(w *protocol.Writer) { w.String(name); w.UUID(protocol.OfflineUUID(name)) })
	c.until(t, 2) // login success
	c.send(3, nil)
	c.until(t, 3) // finish configuration
	c.send(3, nil)
	return c
}

func TestDrainHandsOver(t *testing.T) {
	db := auth.DefaultDB()
	db.Port = 55999
	if c, err := net.DialTimeout("tcp", "127.0.0.1:55999", time.Second); err != nil {
		t.Skip("sem PostgreSQL em 127.0.0.1:55999")
	} else {
		c.Close()
	}
	const port = 55998
	start := func() *guilan.Host {
		h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:" + strconv.Itoa(port), ReusePort: true,
			Accounts: &guilan.Accounts{DB: db},
			Net:      func() mcnet.Options { return mcnet.Options{CompressionThreshold: -1} },
			Setup: func(s *server.Server) error {
				_, err := s.NewWorld("spawn", world.NewFlat(4, 64))
				return err
			}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { h.Stop(protocol.T("fim"), 2*time.Second) })
		select {
		case <-h.AccountsReady():
		case <-time.After(30 * time.Second):
			t.Fatal("no database")
		}
		return h
	}
	state := func(h *guilan.Host, name string) (pending bool) {
		for end := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			if p := h.Server.Player(name); p != nil && p.World() != nil {
				time.Sleep(200 * time.Millisecond)
				pending, _, _ = guilan.LoginState(p)
				return pending
			}
			if time.Now().After(end) {
				t.Fatal("never joined", name)
			}
		}
	}
	old := start()
	a := dial(t, port, "Alice", 2)
	if !state(old, "Alice") {
		t.Fatal("should have to register")
	}
	a.send(4, func(w *protocol.Writer) { w.String("registrar segredo123 segredo123") })
	for end := time.Now().Add(10 * time.Second); state(old, "Alice"); {
		if time.Now().After(end) {
			t.Fatal("never registered")
		}
	}

	fresh := start()
	drained := make(chan struct{})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	go func() { old.Drain(ctx, nil); close(drained) }()
	r := a.until(t, 0x73)
	if host, p := r.String(255), r.VarInt(); host != "127.0.0.1" || p != port {
		t.Fatal("transfer to", host, p)
	}
	a.c.Close()
	b := dial(t, port, "Alice", 3)
	defer b.c.Close()
	if state(fresh, "Alice") {
		t.Fatal("had to log in again")
	}
	select {
	case <-drained:
	case <-time.After(10 * time.Second):
		t.Fatal("drain did not finish")
	}
	// The record is used once: claiming to be transferred is not enough.
	b.c.Close()
	for fresh.Server.Player("Alice") != nil {
		time.Sleep(20 * time.Millisecond)
	}
	c := dial(t, port, "Alice", 3)
	defer c.c.Close()
	if !state(fresh, "Alice") {
		t.Fatal("got in without a handoff")
	}
}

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
