package v110

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// A lookalike carries the real name and comes back as the original; a forged
// mark is ignored.
func TestDisguise(t *testing.T) {
	c := codec(107)
	send := func(s p.ItemStack) (p.ItemStack, p.Compound) {
		w := &p.Writer{}
		writeSlot(c, w, s)
		raw := &p.Reader{B: w.B}
		raw.I16()
		raw.I8()
		raw.I16()
		tag := raw.NBT()
		return readSlot(c, &p.Reader{B: w.B}), tag
	}
	worn := stack("netherite_sword")
	worn.Damage = 7
	for _, s := range []p.ItemStack{stack("netherite_sword"), worn, stack("magma_block"), stack("netherite_ingot")} {
		got, tag := send(s)
		if tag["display"] == nil || got.ID != s.ID || got.Damage != s.Damage || got.Name != nil {
			t.Errorf("%s: %s %+v %v", mcdata.ItemName(s.ID), mcdata.ItemName(got.ID), got, tag)
		}
	}
	for _, n := range []string{"diamond_sword", "stone", "granite", "lime_wool", "golden_apple", "bow"} {
		if _, tag := send(stack(n)); tag != nil {
			t.Error(n, "is its own form", tag)
		}
	}
	id, damage := c.Item(mcdata.ItemID("diamond_sword"))
	w := &p.Writer{}
	w.I16(int16(id))
	w.I8(1)
	w.I16(damage)
	w.NBT(p.Compound{markItem: "netherite_sword", markSignature: "00000000000000000000000000000000"})
	if got := readSlot(c, &p.Reader{B: w.B}); got.ID != mcdata.ItemID("diamond_sword") {
		t.Error("forged", mcdata.ItemName(got.ID))
	}
}

func TestLoadMarkKey(t *testing.T) {
	old := markKey
	defer func() { markKey = old }()
	path := filepath.Join(t.TempDir(), "item.key")
	if err := LoadMarkKey(path); err != nil {
		t.Fatal(err)
	}
	before := sign("x", 1)
	markKey = make([]byte, markKeySize) // another process
	if err := LoadMarkKey(path); err != nil {
		t.Fatal(err)
	}
	if sign("x", 1) != before {
		t.Fatal("the mark changed with a restart")
	}
	if err := os.WriteFile(path, []byte("short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if LoadMarkKey(path) == nil {
		t.Fatal("accepted a short key")
	}
}
