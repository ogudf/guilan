package containers

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func item(n string, c int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(n), c) }

func TestRecipeNamesExist(t *testing.T) {
	for _, m := range []map[string]string{food, metal, other} {
		for in, out := range m {
			for _, n := range []string{in, out} {
				if mcdata.ItemID(n) == 0 {
					t.Error("unknown item", n)
				}
			}
		}
	}
}

func TestClicks(t *testing.T) {
	a, b := item("coal", 10), protocol.ItemStack{}
	s := &screen{name: "chest", n: 1, slots: []*protocol.ItemStack{&a, &b}}
	s.press(0, true) // half
	if a.Count != 5 || s.cursor.Count != 5 {
		t.Fatal("split", a.Count, s.cursor.Count)
	}
	s.press(1, false)
	if b.Count != 5 || !s.cursor.Empty() {
		t.Fatal("put", b.Count)
	}
	s.press(0, false)
	s.gather()
	if s.cursor.Count != 10 || !b.Empty() {
		t.Fatal("gather", s.cursor.Count)
	}
}
