package edit

import (
	"os"
	"testing"

	"github.com/ogudf/guilan/menu"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func TestSchematics(t *testing.T) {
	f := newStudio(t)
	f.build()
	f.do(func(*server.World) {
		f.s.clip = &clip{sx: 1, sy: 1, sz: 1, states: []uint16{1}}
		f.m.filesMenu(f.p, f.s)
		f.press(0) // save: asks the name
		f.m.answer(f.p, &protocol.ChatMessage{Message: "casa"})
	})
	path := f.m.schemPath("casa")
	f.until("saved", func(*server.World) bool { _, err := os.Stat(path); return err == nil })
	f.do(func(*server.World) {
		f.s.clip = nil
		f.m.schematicList(f.p, f.s)
		f.press(0)
	})
	f.until("loaded", func(*server.World) bool { return f.s.clip != nil })
	f.do(func(*server.World) {
		f.m.schematicList(f.p, f.s)
		f.m.click(f.p, &protocol.ClickWindow{WindowID: f.s.menu.Window(f.p.ID()), Slot: 0, Mode: 1})
	})
	f.until("deleted", func(*server.World) bool { _, err := os.Stat(path); return isMissing(err) })
}

func TestPagedList(t *testing.T) {
	f := newStudio(t)
	f.build()
	f.do(func(*server.World) {
		names := make([]string, 50)
		for i := range names {
			names[i] = "n"
		}
		f.m.list(f.p, f.s, "Lista", 0, names, func(n string) menu.Button { return menu.Button{Item: named("paper", n)} })
		count := func() int { _, n := f.s.menu.Shown(f.p.ID()); return n }
		if count() != 47 { // 45 names, next and close
			t.Error(count())
		}
		f.press(53)
		if count() != 7 { // 5 names, previous and close
			t.Error(count())
		}
		f.press(45)
		f.press(49)
		if f.shown() != "" {
			t.Error("not closed")
		}
		f.m.worldList(f.p, f.s)
		if f.shown() != "Mundos" {
			t.Error(f.shown())
		}
	})
}
