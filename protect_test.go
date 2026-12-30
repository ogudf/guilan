package guilan_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/antibot"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/regions"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/sidebar"
	"github.com/ogudf/guilan/tablist"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

func TestIdleKick(t *testing.T) {
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Server: server.Options{IdleKick: time.Second},
		Setup: func(s *server.Server) error {
			// At join: exempting after the spawn would race the idle time,
			// which a slow (-race) spawn outlasts.
			s.Hooks.Join = append(s.Hooks.Join, func(p *server.Player) { p.SetIdleExempt(p.Name() == "Protegido") })
			_, err := s.NewWorld("spawn", world.NewFlat(4, 64))
			return err
		}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 2*time.Second)
	for _, name := range []string{"Parado", "Protegido"} {
		b, err := testbot.Dial(h.Addr(), testbot.Options{Name: name})
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		if err := b.Spawned(); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(3 * time.Second)
	players := h.Server.Players()
	if len(players) != 1 || players[0].Name() != "Protegido" {
		var names []string
		for _, p := range players {
			names = append(names, p.Name())
		}
		t.Fatalf("online: %v, want only Protegido", names)
	}
}

// A required pack: refusing or ignoring it gets the player kicked.
func TestRequirePack(t *testing.T) {
	for name, c := range map[string]struct {
		answer []int32
		kicked bool
	}{
		"accepted": {[]int32{protocol.PackAccepted, protocol.PackLoaded}, false},
		"declined": {[]int32{protocol.PackDeclined}, true},
		"failed":   {[]int32{protocol.PackAccepted, protocol.PackFailed}, true},
		"silent":   {nil, true},
	} {
		t.Run(name, func(t *testing.T) {
			// A slow (-race) spawn outlasts a short timeout, which would
			// kick before the answer.
			const timeout = 5 * time.Second
			h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0",
				Server: server.Options{PackTimeout: timeout},
				Setup: func(s *server.Server) error {
					s.Hooks.EnterWorld = append(s.Hooks.EnterWorld, func(p *server.Player, _ *server.World) {
						p.RequirePack(protocol.ResourcePack{URL: "http://localhost/p.zip"}, protocol.T("sem pack"))
					})
					_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
					return err
				}})
			if err != nil {
				t.Fatal(err)
			}
			defer h.Stop(protocol.T("fim"), time.Second)
			bot, err := testbot.Dial(h.Addr(), testbot.Options{Name: "ana"})
			if err != nil {
				t.Fatal(err)
			}
			defer bot.Close()
			if err := bot.Spawned(); err != nil {
				t.Fatal(err)
			}
			for _, status := range c.answer {
				w := &protocol.Writer{}
				w.VarInt(0x21) // resource pack response, 1.17.1
				w.VarInt(status)
				if err := bot.Raw(w.B); err != nil {
					t.Fatal(err)
				}
			}
			// Kicked by the answer well before the timeout; the other cases
			// have to outlast it.
			wait := 2 * time.Second
			if c.answer == nil || !c.kicked {
				wait += timeout
			}
			err = bot.Wait(wait, func() bool { return bot.Kicked != "" })
			if kicked := bot.Kicked != ""; kicked != c.kicked {
				t.Fatalf("kicked %v (%q, %v), want %v", kicked, bot.Kicked, err, c.kicked)
			}
		})
	}
}

// Regions, void, cooldowns, stock, sidebar layers and the tab list, together.
func TestGameHelpers(t *testing.T) {
	var w *server.World
	var set *regions.Set
	joined := make(chan string, 4)
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) (err error) {
		set = regions.Attach(s)
		tablist.Attach(s, tablist.Options{Joined: func(p *server.Player) protocol.Text {
			joined <- p.Name()
			return protocol.T(p.Name())
		}})
		w, err = s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	p, err := h.Server.AddVirtualPlayer("aaa", nil, w, w.Blocks.Spawn, protocol.Survival)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-joined:
	case <-time.After(10 * time.Second):
		t.Fatal("never joined")
	}
	do := func(fn func()) {
		done := make(chan struct{})
		w.Post(func() { defer close(done); fn() })
		<-done
	}
	spawn := w.Blocks.Spawn
	move := func(to protocol.Vec3) {
		p.Input(&protocol.PlayerMove{Pos: to, HasPos: true, OnGround: true})
		time.Sleep(200 * time.Millisecond)
	}
	steps := 0
	do(func() {
		set.Add(w, regions.Region{
			Box:      world.AABB{Min: protocol.Vec3{X: spawn.X + 2, Y: 0, Z: -100}, Max: protocol.Vec3{X: spawn.X + 10, Y: 255, Z: 100}},
			CanEnter: func(p *server.Player) (bool, protocol.Text) { return p.Sneaking(), protocol.T("não") },
			Step:     func(*server.Player, protocol.BlockPos) { steps++ },
		})
	})
	move(spawn.Add(protocol.Vec3{X: 3}))
	do(func() {
		if p.Location().Vec3 != spawn.Vec3 {
			t.Error("entered a closed region", p.Location())
		}
	})
	p.Input(&protocol.EntityAction{Action: protocol.StartSneaking})
	move(spawn.Add(protocol.Vec3{X: 3}))
	move(spawn.Add(protocol.Vec3{X: 3.1}))
	do(func() {
		if steps != 1 {
			t.Error("steps:", steps)
		}
		w.Rules.Void = spawn.Y - 5
	})
	move(spawn.Add(protocol.Vec3{Y: -20}))
	do(func() {
		if p.Location().Vec3 != spawn.Vec3 {
			t.Error("not rescued from the void", p.Location())
		}
		if !p.Cooldown("x", 100) || p.Cooldown("x", 100) {
			t.Error("cooldown")
		}
		inv := p.Inventory()
		inv.Set(server.SlotMain, protocol.Stack(1, 10))
		any := func(protocol.ItemStack) bool { return true }
		if inv.Take(11, any) || !inv.Take(4, any) || inv.Count(any) != 6 {
			t.Error("stock", inv.Count(any))
		}
		a, b := []protocol.Text{protocol.T("a"), protocol.T("b")}, []protocol.Text{protocol.T("c")}
		sidebar.Show(p, "base", protocol.T("t"), a)
		sidebar.Show(p, "duel", protocol.T("d"), b)
		sidebar.Show(p, "base", protocol.T("t"), a) // stays below
		if n := len(sidebar.Lines(p)); n != 1 {
			t.Error("top layer:", n)
		}
		sidebar.Hide(p, "duel")
		if n := len(sidebar.Lines(p)); n != 2 {
			t.Error("layer below:", n)
		}
	})
}

// A client that stays in the air sending the same position is removed, with no
// anticheat on.
func TestMovementWatch(t *testing.T) {
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0",
		AntiBot: antibot.DefaultConfig,
		Setup: func(s *server.Server) error {
			_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
			return err
		}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), time.Second)
	b, err := testbot.Dial(h.Addr(), testbot.Options{Name: "boia"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if err := b.Spawned(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3500 * time.Millisecond) // the world loading grace
	for range 40 {
		if b.Move(protocol.Vec3{X: 0.5, Y: 90, Z: 0.5}) != nil {
			break
		}
		time.Sleep(60 * time.Millisecond)
	}
	if err := b.Wait(3*time.Second, func() bool { return b.Kicked != "" }); err != nil {
		t.Fatal("not kicked:", err)
	}
}
