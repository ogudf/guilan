package server

import (
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestSweep(t *testing.T) {
	s, w := stopped(t, Options{})
	p, _ := add(w, "Ana")
	p.inv.slots[SlotHotbar] = protocol.Stack(mcdata.ItemID("iron_sword"), 1)
	p.onGround, p.ticks = true, 100
	if !p.sweeps() {
		t.Fatal("a charged sword standing still")
	}
	for name, spoil := range map[string]func(){
		"sprinting":  func() { p.sprinting = true },
		"in the air": func() { p.onGround = false },
		"just swung": func() { p.swungAt = p.ticks },
		"running":    func() { p.stride, p.strideAt = 1, p.ticks },
		"empty hand": func() { p.inv.slots[SlotHotbar] = protocol.ItemStack{} },
	} {
		sprinting, onGround, swungAt, stride, slots := p.sprinting, p.onGround, p.swungAt, p.stride, p.inv.slots
		spoil()
		if p.sweeps() {
			t.Error(name)
		}
		p.sprinting, p.onGround, p.swungAt, p.stride, p.inv.slots = sprinting, onGround, swungAt, stride, slots
	}

	at := p.loc.Vec3
	spawn := func(typ string, x float64) *Entity {
		e := w.Spawn(NewEntity(typ, protocol.Location{Vec3: at.Add(protocol.Vec3{X: x})}))
		p.viewing[e.EntityID()] = e
		return e
	}
	hit, near := spawn("zombie", 1), spawn("zombie", 1.5)
	spawn("zombie", 6)
	spawn("item", 1.2)
	var swept []*Entity
	s.Hooks.Attack = append(s.Hooks.Attack, func(e *InteractEvent) {
		if e.Sweep {
			swept = append(swept, e.Target)
		}
	})
	p.sweep(hit, hit.Box(), protocol.MainHand)
	if len(swept) != 1 || swept[0] != near {
		t.Fatal("swept", len(swept))
	}
}
