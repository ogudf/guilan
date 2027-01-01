package menu_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/menu"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func TestHub(t *testing.T) {
	var hub *menu.Hub
	var w *server.World
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) (err error) {
		hub = menu.Attach(s)
		w, err = s.NewWorld("spawn", world.NewFlat(8, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("end"), 3*time.Second)
	p, err := h.Server.AddVirtualPlayer("Ana", nil, w, w.Blocks.Spawn, protocol.Survival)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	p.Do(func() {
		defer close(done)
		m := hub.Of(p)
		if m != hub.Of(p) {
			t.Error("two managers")
		}
		if n := len(m.Inventory(p.ID())); n != 36 {
			t.Error("inventory", n)
		}
		open := menu.Menu{Build: func() map[int]menu.Button { return nil }}
		hub.Open(p, open)
		id := m.Window(p.ID())
		hub.Refresh(p)
		if id == 0 || h.Server.Hooks.Click.All()[0](p, &protocol.ClickWindow{WindowID: id}) {
			t.Error("click hook", id)
		}
		h.Server.Hooks.Closed.All()[0](p, id)
		if m.Window(p.ID()) != 0 {
			t.Error("closed hook")
		}
		hub.Open(p, open)
		hub.Close(p)
		if m.Window(p.ID()) != 0 {
			t.Error("close")
		}
	})
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout")
	}
}
