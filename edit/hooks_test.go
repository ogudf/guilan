package edit

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func TestOtherHalf(t *testing.T) {
	door := mcdata.State("oak_door")
	at := pos{Y: 5}
	if o, ok := otherHalf(at, mcdata.With(door, "half", "lower")); !ok || o.Y != 6 {
		t.Fatal(o)
	}
	if o, ok := otherHalf(at, mcdata.With(door, "half", "upper")); !ok || o.Y != 4 {
		t.Fatal(o)
	}
	if _, ok := otherHalf(at, mcdata.State("stone")); ok {
		t.Fatal("stone has one half")
	}
}

// Without build mode the world is protected, and rules make exceptions.
func TestRulesInWorld(t *testing.T) {
	f := newStudio(t)
	door, plate := pos{X: 2, Y: 65}, pos{X: 4, Y: 65}
	f.do(func(w *server.World) {
		w.SetBlock(door, mcdata.State("oak_door"))
		dig := func() bool {
			e := &server.DigEvent{Player: f.p, Pos: pos{Y: 64}, State: w.Block(pos{Y: 64}), Status: protocol.DigStart}
			f.m.dig(e)
			return !e.Cancelled
		}
		place := func() bool {
			e := &server.PlaceEvent{Player: f.p, Pos: plate, State: mcdata.State("stone")}
			f.m.place(e)
			return !e.Cancelled
		}
		if dig() || place() {
			t.Error("protected by default")
		}
		f.m.addRule(f.p, rule{World: allWorlds, Scope: scopeType, Block: "*", Event: evBreak, Action: actAllow})
		if !dig() {
			t.Error("allowed by rule")
		}
		f.m.addRule(f.p, rule{World: w.Name(), Scope: scopeType, Block: "portas", Event: evClick, Action: actOpen})
		use := &server.UseEvent{Player: f.p, Block: &protocol.PlayerPlace{Pos: door}}
		f.m.use(use)
		if !use.Cancelled || mcdata.Property(w.Block(door), "open") != "true" {
			t.Error("the rule opens the door")
		}
		f.m.toggle(w, door, 0)
		if mcdata.Property(w.Block(door), "open") != "false" {
			t.Error("closed again")
		}
		f.m.addRule(f.p, rule{World: w.Name(), Scope: scopeBlock, Min: door.Add(0, -1, 0), Max: door.Add(0, -1, 0),
			Event: evStep, Action: actDeny})
		step := &server.MoveEvent{Player: f.p, To: protocol.Location{Vec3: door.Add(0, -1, 0).Center()}}
		f.m.move(step)
		block := [3]float64{6, 65, 0}
		f.m.act(f.p, verdict{actions: []rule{
			{Action: actBlock, Text: "stone", At: &block},
			{Action: actMessage, Text: "oi"},
			{Action: actSound, Text: "block.note_block.bell"},
			{Action: actTeleport, At: &[3]float64{1, 70, 1}},
		}}, door, 0)
		if w.Block(pos{X: 6, Y: 65}) != mcdata.State("stone") || f.p.Location().Y != 70 {
			t.Error("actions", f.p.Location())
		}
	})
}
