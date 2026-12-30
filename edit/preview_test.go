package edit

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/server"
)

func TestGhosts(t *testing.T) {
	f := newStudio(t)
	f.do(func(w *server.World) {
		b := box{pos{Y: 64}, pos{X: 1, Y: 65, Z: 1}}
		g, n := ghosts(w, emptying(b))
		if n != 4 || g[pos{Y: 64}] != mcdata.State("red_stained_glass") {
			t.Error("removed blocks show", n)
		}
		huge := box{pos{Y: 70}, pos{X: 999, Y: 80, Z: 999}}
		g, n = ghosts(w, painting(huge, pattern{states: []uint16{1}}, mask{}, nil))
		if n != -1 || len(g) == 0 || len(g) > 8000 {
			t.Error("only the frame", n, len(g))
		}
	})
}

func TestConfirmAndCancel(t *testing.T) {
	f := newStudio(t)
	f.build()
	at := pos{X: 3, Y: 66, Z: 3}
	fill := operation{[]box{{pos{X: 2, Y: 65, Z: 2}, pos{X: 4, Y: 67, Z: 4}}}, func(pos, uint16) uint16 { return 1 }}
	f.do(func(w *server.World) {
		f.m.confirm(f.p, f.s) // nothing pending
		f.m.show(f.p, f.s, "nada", emptying(fill.boxes[0]), nil)
		if f.s.pending != nil {
			t.Error("nothing would change")
		}
		f.m.show(f.p, f.s, "encher", fill, nil)
		if f.s.pending == nil || len(f.s.ghost) != 27 || w.Block(at) != 0 {
			t.Error("preview changes the world or shows nothing", len(f.s.ghost))
		}
		f.m.cancel(f.p, f.s)
		if f.s.pending != nil {
			t.Error("not cancelled")
		}
		f.m.cancel(f.p, f.s)
		if f.s.has != [2]bool{} {
			t.Error("selection kept")
		}
		f.m.show(f.p, f.s, "encher", fill, nil)
		f.m.confirm(f.p, f.s)
	})
	f.until("applied", func(w *server.World) bool { return w.Block(at) == 1 })
}
