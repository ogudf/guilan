package edit

import (
	"slices"
	"testing"

	"github.com/ogudf/guilan/server"
)

func TestMenuHelpers(t *testing.T) {
	l := toggleName(toggleName(nil, "a"), "b")
	if l = toggleName(l, "a"); !slices.Equal(l, []string{"b"}) {
		t.Fatal(l)
	}
	if got := len(toggleName(make([]string, 32), "x")); got != 32 {
		t.Fatal("limit", got)
	}
	if icon("oak_stairs[half=top]") != "oak_stairs" || icon("nope") != "barrier" || itemExists("nope") {
		t.Fatal("icon")
	}
	for _, name := range palette {
		if icon(name) != name {
			t.Error("palette block without an item:", name)
		}
	}
	if !inWorld(box{}) || inWorld(box{max: pos{X: 4e7}}) {
		t.Fatal("limits")
	}
}

func TestOperationMenus(t *testing.T) {
	f := newStudio(t)
	f.build()
	f.do(func(*server.World) {
		for _, slot := range []int{0, 2, 3, 18, 19, 20, 21} {
			f.m.shapeMenu(f.p, f.s)
			f.press(slot)
			if f.s.pending == nil {
				t.Error("no preview from slot", slot)
			}
			f.s.pending = nil
		}
		f.m.blockMenu(f.p, f.s)
		f.press(1) // cobblestone in the pattern
		if !slices.Equal(f.s.blocks, []string{"stone", "cobblestone"}) {
			t.Error(f.s.blocks)
		}
		f.press(46)
		if !slices.Equal(f.s.blocks, []string{"air"}) {
			t.Error(f.s.blocks)
		}
		f.press(49)
		if !f.s.not {
			t.Error("mask not inverted")
		}
		f.press(50)
		if f.s.not || f.s.mask != nil {
			t.Error("mask not cleared")
		}
		f.m.shapeMenu(f.p, f.s)
		f.press(27) // radius stepper
		if f.s.radius != 6 {
			t.Error(f.s.radius)
		}
		f.m.clipMenu(f.p, f.s)
		f.press(0) // copy
	})
	f.until("copied", func(*server.World) bool { return f.s.clip != nil })
	f.do(func(*server.World) {
		for _, slot := range []int{2, 3, 4} {
			f.m.clipMenu(f.p, f.s)
			f.press(slot)
		}
	})
}
