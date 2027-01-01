package drops_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/drops"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// A manual world takes no item entities, so the throw must stay refused: the
// server removes the item from the hand of an accepted one.
func TestThrowInManualWorldKeepsItem(t *testing.T) {
	var w *server.World
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) (err error) {
		w, err = s.NewWorld("spawn", world.NewFlat(8, 64))
		if err == nil {
			w.Manual = true
		}
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	p, err := h.Server.AddVirtualPlayer("Ana", nil, w, protocol.Location{}, protocol.Survival)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	p.Do(func() {
		defer close(done)
		p.Inventory().Set(server.SlotHotbar, protocol.Stack(mcdata.ItemID("stick"), 3))
		ev := &server.ItemEvent{Player: p, Status: protocol.DropStack, Cancel: server.Cancel{Cancelled: true}}
		drops.ThrowKey(&drops.Manager{}, ev)
		if !ev.Cancelled {
			t.Error("throw accepted in a manual world")
		}
	})
	<-done
}
