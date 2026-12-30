package edit

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func TestBuildMode(t *testing.T) {
	f := newStudio(t)
	apple := protocol.Stack(mcdata.ItemID("apple"), 3)
	f.do(func(w *server.World) {
		f.p.Inventory().Set(20, apple)
		if f.m.Passthrough(f.p, &protocol.ArmSwing{}) || f.m.Building(f.p) {
			t.Error("building from nowhere")
		}
		if !f.m.enterBuild(f.p) || !f.m.enterBuild(f.p) || !f.m.Passthrough(f.p, &protocol.ArmSwing{}) {
			t.Error("not building")
		}
		if !f.p.Inventory().Get(20).Empty() || f.p.GameMode() != protocol.Creative {
			t.Error("inventory not stored")
		}
		if !f.m.leaveBuild(f.p, true) || f.m.leaveBuild(f.p, true) {
			t.Error("leaving")
		}
		if f.p.Inventory().Get(20).Count != 3 || f.p.GameMode() != protocol.Survival {
			t.Error("inventory not restored")
		}
		if !f.m.Editable(w) || IsCustom(w) || f.m.Editable(nil) {
			t.Error("editable")
		}
		f.p.SetGameMode(protocol.Creative)
		if f.m.enterBuild(f.p) {
			t.Error("creative inventory would be lost")
		}
	})
}

func TestLoadSpawn(t *testing.T) {
	f := newStudio(t)
	log := f.m.opt.Log
	fallbackUsed := 0
	LoadSpawn(t.TempDir(), log, func() *world.World { fallbackUsed++; return world.New() })
	if fallbackUsed != 1 {
		t.Fatal("missing spawn", fallbackUsed)
	}
	saved := make(chan error, 1)
	f.do(func(w *server.World) { w.SaveMCA(f.m.worldFile(spawnName), func(err error) { saved <- err }) })
	if err := <-saved; err != nil {
		t.Fatal(err)
	}
	w := LoadSpawn(f.m.opt.Dir, log, func() *world.World { fallbackUsed++; return world.New() })
	if fallbackUsed != 1 || w.Block(protocol.BlockPos{Y: 64}) == 0 {
		t.Fatal("saved spawn not loaded")
	}
}
