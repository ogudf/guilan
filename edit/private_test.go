package edit

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/server"
)

func TestPrivateWorld(t *testing.T) {
	f := newStudio(t)
	f.build()
	stone, at := mcdata.State("stone"), pos{X: 3, Y: 66, Z: 3}
	var normal *server.World
	f.do(func(w *server.World) {
		normal = w
		f.m.apply(f.p, w) // no copy yet: only a message
		f.m.enterPrivate(f.p, f.s)
	})
	f.until("in the copy", func(w *server.World) bool { return isPrivate(w) })
	f.do(func(w *server.World) {
		if f.m.shortName(w) != spawnName || f.m.ruleName(w) != normal.Name() || f.m.home(f.p, w) != normal || !IsCustom(w) {
			t.Error("names of a copy")
		}
		w.SetBlock(at, stone)
		f.m.apply(f.p, w)
	})
	applied := make(chan bool, 1)
	f.until("applied", func(*server.World) bool {
		normal.Post(func() { applied <- normal.Block(at) == stone })
		return <-applied
	})
	f.do(func(*server.World) { f.m.leavePrivate(f.p, f.s) })
	f.until("home", func(w *server.World) bool { return w == normal })
	f.do(func(*server.World) { f.m.enterPrivate(f.p, f.s) })
	f.until("back in the copy", func(w *server.World) bool { return isPrivate(w) })
	f.do(func(w *server.World) { f.m.discard(f.p, f.s, w) })
	f.until("discarded", func(w *server.World) bool { return w == normal && len(f.m.privates) == 0 })
	if !f.m.Building(f.p) {
		t.Fatal("build mode lost on the way")
	}
}
