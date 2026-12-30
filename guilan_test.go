package guilan_test

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/plugin"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

func TestStart(t *testing.T) {
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) error {
		_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	b, err := testbot.Dial(h.Addr(), testbot.Options{Name: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if err := b.Spawned(); err != nil {
		t.Fatal(err)
	}
}

func TestStartWithoutWorld(t *testing.T) {
	if _, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0"}); err == nil {
		t.Fatal("started without a world")
	}
}

// Do in Join runs once the player is in its first world.
func TestDoBeforeFirstWorld(t *testing.T) {
	ran := make(chan *server.World, 1)
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) error {
		s.Hooks.Join = append(s.Hooks.Join, func(p *server.Player) {
			p.Do(func() { ran <- p.World() })
		})
		_, err := s.NewWorld("spawn", world.NewFlat(8, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	b, err := testbot.Dial(h.Addr(), testbot.Options{Name: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	select {
	case w := <-ran:
		if w == nil {
			t.Fatal("ran without a world")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Do was dropped")
	}
}

// The guilan must stay usable by other games.
func TestGuilanImportsNoGame(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-test", "-f", "{{with .Module}}{{.Path}}{{end}}", "./...").Output()
	if err != nil {
		t.Skip("go list:", err)
	}
	for _, p := range strings.Fields(string(out)) {
		// Local modules, such as a game, have no domain in their path.
		if p != "guilan" && !strings.Contains(p, ".") {
			t.Error("guilan depends on", p)
		}
	}
}

func TestHostPlugins(t *testing.T) {
	var log []string
	mk := func(name string) plugin.Api {
		return plugin.Api{Name: name, OnEnable: func(c *plugin.Context) error {
			log = append(log, "+"+name)
			c.OnUnload(func() { log = append(log, "-"+name) })
			return nil
		}}
	}
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Containers: true, Plugins: []plugin.Api{mk("um")},
		Setup: func(s *server.Server) error {
			_, err := s.NewWorld("spawn", world.NewFlat(8, 64))
			return err
		}})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.LoadPlugin(mk("dois")); err != nil {
		t.Fatal(err)
	}
	if err := h.LoadPlugins(mk("tres"), mk("quatro")); err != nil {
		t.Fatal(err)
	}
	if err := h.UnloadPlugin("dois"); err != nil || len(h.Server.Plugins()) != 3 {
		t.Fatal(err, h.Server.Plugins())
	}
	h.Stop(protocol.T("fim"), 3*time.Second)
	if len(log) != 8 || log[7] != "-um" {
		t.Fatal(log)
	}
}
