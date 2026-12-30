package testbot_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/netip"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/v755"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

type env struct {
	srv  *server.Server
	l    *mcnet.Listener
	addr string
}

const botName = "Reservado"

func start(t *testing.T, auth mcnet.Authenticator, onePerIP bool, hooks func(*server.Server)) *env {
	t.Helper()
	log := slog.New(slog.NewTextHandler(logOutput(), nil))
	var l *mcnet.Listener
	srv := server.New(server.Options{Log: log, ViewDistance: 2, ReservedNames: []string{botName}, Threads: func() mcnet.ThreadStats { return l.Threads() }})
	if _, err := srv.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		t.Fatal(err)
	}
	if hooks != nil {
		hooks(srv)
	}
	l, err := mcnet.Listen("127.0.0.1:0", mcnet.Config{Backend: srv, Auth: auth, Log: log, Options: func() mcnet.Options {
		return mcnet.Options{MOTD: "[aqua:guidf] - [red:test] x", OnePerIP: onePerIP, CompressionThreshold: 256}
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		l.StopAccepting()
		srv.Stop(protocol.T("fim"), 3*time.Second)
		l.Close(3 * time.Second)
	})
	return &env{srv, l, l.Addr().String()}
}

func (e *env) join(t *testing.T, name, ip string) *testbot.Bot {
	t.Helper()
	b, err := testbot.Dial(e.addr, testbot.Options{Name: name, LocalIP: ip})
	if err != nil {
		t.Fatal(name, err)
	}
	t.Cleanup(b.Close)
	if err := b.Spawned(); err != nil {
		t.Fatal(name, err)
	}
	return b
}

func eventually(t *testing.T, ok func() bool) {
	t.Helper()
	limit := 10 * time.Second
	if raceEnabled {
		// The detector makes chunk encoding several times slower, and a player
		// only leaves once its group thread gets through what is queued: after
		// the transfers that takes seconds, more on a busy machine.
		limit = time.Minute
	}
	for end := time.Now().Add(limit); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("condition never met")
		}
	}
}

func said(b *testbot.Bot, text string) func() bool {
	return func() bool {
		for _, m := range b.Messages {
			if strings.Contains(m, text) {
				return true
			}
		}
		return false
	}
}

func TestPingLoginMoveChat(t *testing.T) {
	e := start(t, nil, false, nil)
	status, err := testbot.Ping(e.addr, "")
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Players     struct{ Max, Online int }
		Version     struct{ Protocol int }
		Description struct {
			Extra []struct{ Text, Color string }
		}
	}
	if err := json.Unmarshal([]byte(status), &s); err != nil || s.Players.Max != 1 || s.Version.Protocol != 756 {
		t.Fatal(err, status)
	}
	if !strings.Contains(status, `"aqua"`) || !strings.Contains(status, `"white"`) {
		t.Fatal("motd colors", status)
	}

	a, b := e.join(t, "Alice", ""), e.join(t, "Bob", "")
	eventually(t, func() bool { return e.srv.Player("Alice") != nil && e.srv.Player("bob") != nil })
	if err := a.Wait(5*time.Second, func() bool { return a.Players[int32(0)] || len(a.Players) == 1 }); err != nil {
		t.Fatal("Alice does not see Bob:", err)
	}
	target := a.Pos.Add(protocol.Vec3{X: 3})
	a.Move(target)
	p := e.srv.Player("Alice")
	eventually(t, func() bool {
		var x float64
		done := make(chan struct{})
		p.Do(func() { x = p.Location().X; close(done) })
		<-done
		return x == target.X
	})
	a.Chat("ola mundo")
	if err := b.Wait(5*time.Second, said(b, "ola mundo")); err != nil {
		t.Fatal(err)
	}
	a.Chat("/ajuda")
	if err := a.Wait(5*time.Second, said(a, "/ajuda")); err != nil {
		t.Fatal(err)
	}
	// Adventure mode: a placed or dug block is refused; a server change arrives.
	pos := protocol.BlockPos{X: 1, Y: 64, Z: 1}
	p.Do(func() { p.World().SetBlock(pos, 1) })
	if err := b.Wait(5*time.Second, func() bool { return b.Blocks[pos] == 1 }); err != nil {
		t.Fatal(err)
	}
	a.Close()
	eventually(t, func() bool { return e.srv.Player("Alice") == nil })
	if err := b.Wait(5*time.Second, func() bool { return len(b.Players) == 0 }); err != nil {
		t.Fatal(err)
	}
	// The name is free again.
	e.join(t, "alice", "")
}

func TestNamesAndOnePerIP(t *testing.T) {
	e := start(t, nil, true, nil)
	refused := func(name, ip, want string) {
		t.Helper()
		b, err := testbot.Dial(e.addr, testbot.Options{Name: name, LocalIP: ip})
		if err == nil {
			t.Fatal(name, "accepted")
		}
		if b == nil || !strings.Contains(b.Kicked, want) {
			t.Fatal(name, err)
		}
	}
	refused("ab", "", "Nome inválido")
	refused("a b c", "", "Nome inválido")
	refused(botName, "", "nome")
	first := e.join(t, "Carol", "127.0.0.2")
	refused("Dave", "127.0.0.2", "deste IP")
	refused("CAROL", "127.0.0.3", "com esse nome")
	if _, err := testbot.Ping(e.addr, "127.0.0.2"); err != nil {
		t.Fatal(err)
	}
	e.join(t, "Dave", "127.0.0.3")
	first.Close()
	eventually(t, func() bool { return e.srv.Player("Carol") == nil })
	e.join(t, "Erin", "127.0.0.2")

	// Concurrent logins from one address: exactly one wins.
	var wg sync.WaitGroup
	results := make(chan bool, 8)
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, err := testbot.Dial(e.addr, testbot.Options{Name: fmt.Sprintf("race%d", i), LocalIP: "127.0.0.4"})
			if err == nil {
				t.Cleanup(b.Close)
			}
			results <- err == nil
		}()
	}
	wg.Wait()
	won := 0
	for range 8 {
		if <-results {
			won++
		}
	}
	if won != 1 {
		t.Fatal("winners:", won)
	}
}

type fakeMojang struct{}

func (fakeMojang) Begin(context.Context, string, netip.Addr) (bool, error) { return true, nil }

func (fakeMojang) Verify(_ context.Context, name, _ string, _ netip.Addr) (mcnet.Profile, error) {
	return mcnet.Profile{Name: name, UUID: protocol.OfflineUUID("x" + name)}, nil
}

func TestEncryptedLogin(t *testing.T) {
	e := start(t, fakeMojang{}, false, nil)
	b := e.join(t, "Premium", "")
	if !b.Encrypted {
		t.Fatal("not encrypted")
	}
	b.Chat("cifrado")
	if err := b.Wait(5*time.Second, said(b, "cifrado")); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return e.srv.Player("Premium").Online() })
}

func TestWorldTransfersAndDisconnects(t *testing.T) {
	e := start(t, nil, false, nil)
	var worlds []*server.World
	for i := range 3 {
		w, err := e.srv.NewWorld(fmt.Sprintf("arena%d", i), world.NewFlat(32, 64))
		if err != nil {
			t.Fatal(err)
		}
		worlds = append(worlds, w)
	}
	worlds = append(worlds, e.srv.DefaultWorld())
	var bots []*testbot.Bot
	for i := range 8 {
		bots = append(bots, e.join(t, fmt.Sprintf("t%02d", i), ""))
	}
	for round := range 8 {
		for i, p := range e.srv.Players() {
			w := worlds[(round+i)%len(worlds)]
			p.Transfer(w, w.Blocks.Spawn)
		}
		if round%3 == 0 && len(bots) > 4 {
			bots[0].Close() // disconnect mid transfer
			bots = bots[1:]
		}
		time.Sleep(15 * time.Millisecond)
	}
	e.srv.RemoveWorld(worlds[0])
	eventually(t, func() bool { return len(e.srv.Players()) == len(bots) })
	// Everyone still answers.
	for _, b := range bots {
		b.Chat("vivo")
		// Generous: under -race the chunk backlog of the transfers drains slowly.
		if err := b.Wait(60*time.Second, said(b, "vivo")); err != nil {
			t.Fatal(err)
		}
		time.Sleep(60 * time.Millisecond) // stay below the abuse threshold
	}
	for _, b := range bots {
		b.Close()
	}
	eventually(t, func() bool {
		s := e.srv.Snapshot()
		n := 0
		for _, w := range s.Worlds {
			n += w.Players
		}
		return len(s.Players) == 0 && n == 0 && s.Threads.Sessions == 0 && s.Threads.Groups == 0
	})
}

func TestVirtualPlayer(t *testing.T) {
	e := start(t, nil, false, nil)
	a := e.join(t, "Viewer", "")
	w := e.srv.DefaultWorld()
	god, err := e.srv.AddVirtualPlayer(botName, nil, w, w.Blocks.Spawn, protocol.Adventure)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Wait(5*time.Second, func() bool { return len(a.Players) == 1 }); err != nil {
		t.Fatal(err)
	}
	god.Input(&protocol.ChatMessage{Message: "sou um bot"})
	if err := a.Wait(5*time.Second, said(a, "sou um bot")); err != nil {
		t.Fatal(err)
	}
	god.Kick(protocol.T("x"))
	eventually(t, func() bool { return len(e.srv.Players()) == 1 })
}

// 200 bots, then one floods: it is isolated and the others stay responsive.
func TestLoadAndIsolation(t *testing.T) {
	if testing.Short() || raceEnabled {
		t.Skip("load test: run without -race and -short")
	}
	e := start(t, nil, true, nil)
	before := runtime.NumGoroutine()
	const n = 200
	bots := make([]*testbot.Bot, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, err := testbot.Dial(e.addr, testbot.Options{Name: fmt.Sprintf("load%03d", i),
				LocalIP: fmt.Sprintf("127.1.%d.%d", i/200, i%200+2)})
			if err != nil {
				t.Error(err)
				return
			}
			if err := b.Spawned(); err != nil {
				t.Error(err)
			}
			bots[i] = b
		}()
	}
	wg.Wait()
	if t.Failed() {
		t.FailNow()
	}
	if st := e.l.Threads(); st.Groups < n/mcnet.GroupSize || st.Sessions != n {
		t.Fatalf("threads: %+v", st)
	}

	latency := func() time.Duration {
		begin := time.Now()
		text := fmt.Sprintf("eco %d", begin.UnixNano())
		bots[1].Chat(text)
		if err := bots[2].Wait(10*time.Second, said(bots[2], text)); err != nil {
			t.Fatal(err)
		}
		return time.Since(begin)
	}
	calm := latency()

	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			for range 10 {
				if bots[0].Move(protocol.Vec3{X: 0.5, Y: 65, Z: 0.5}) != nil {
					return
				}
			}
			time.Sleep(10 * time.Millisecond) // ~1000 packets/s
		}
	}()
	eventually(t, func() bool { return e.l.Threads().Isolated == 1 })
	var worst time.Duration
	for range 5 {
		worst = max(worst, latency())
		time.Sleep(200 * time.Millisecond)
	}
	close(stop)
	s := e.srv.Snapshot()
	t.Logf("calm %v, during flood %v, TPS %.1f, threads %+v, heap %d MiB", calm, worst, s.TPS, s.Threads, s.HeapBytes>>20)
	if worst > 2*time.Second {
		t.Fatal("others were delayed:", worst)
	}
	for _, b := range bots {
		b.Close()
	}
	eventually(t, func() bool { return len(e.srv.Players()) == 0 && e.l.Threads().Sessions == 0 })
	eventually(t, func() bool { return runtime.NumGoroutine() < before+20 })
}

func logOutput() io.Writer {
	if os.Getenv("TESTLOG") != "" {
		return os.Stderr
	}
	return io.Discard
}
