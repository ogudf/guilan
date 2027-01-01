package containers

import (
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// Dispensers, droppers and crafters, as redstone fires them.

var sideOffset = map[protocol.Face]protocol.BlockPos{protocol.FaceBottom: {Y: -1}, protocol.FaceTop: {Y: 1},
	protocol.FaceNorth: {Z: -1}, protocol.FaceSouth: {Z: 1}, protocol.FaceWest: {X: -1}, protocol.FaceEast: {X: 1}}

func (m *Manager) dispense(e *server.DispenseEvent) {
	if e.Cancelled {
		return
	}
	w, pos := e.World, e.Pos
	r := m.room(w)
	b := r.get(w, pos)
	if b == nil {
		return
	}
	d := sideOffset[e.Facing]
	front := pos.Add(d.X, d.Y, d.Z)
	if e.Block == "crafter" {
		m.craft(r, w, pos, b, d, front)
		return
	}
	// One of the filled slots, each as likely.
	slot, n := -1, 0
	for i, it := range b.items {
		if !it.Empty() {
			if n++; rand.IntN(n) == 0 {
				slot = i
			}
		}
	}
	if slot < 0 {
		w.Sound("block.dispenser.fail", pos.Center(), 1, 1.2)
		return
	}
	it := &b.items[slot]
	if e.Block == "dropper" {
		if to := r.view(w, front); to != nil {
			one := *it
			one.Count = 1
			if insert(&one, to, 1) > 0 {
				take(it)
				m.touched(r, w, pos, front)
			}
			return
		}
		m.eject(w, pos, d, take(it))
	} else {
		m.use1(w, pos, front, d, b, it)
	}
	w.Sound("block.dispenser.dispense", pos.Center(), 1, 1)
	m.touched(r, w, pos)
}

// take removes one from a stack and returns it.
func take(it *protocol.ItemStack) protocol.ItemStack {
	one := *it
	one.Count = 1
	if it.Count--; it.Count <= 0 {
		*it = protocol.ItemStack{}
	}
	return one
}

// touched shows the change to who has the containers open and to comparators.
func (m *Manager) touched(r *room, w *server.World, changed ...protocol.BlockPos) {
	for _, pos := range changed {
		w.UpdateRedstone(pos)
		for _, win := range r.open {
			if win.st == nil && win.shop == nil && win.pos == pos {
				r.show(win, r.view(w, pos))
			}
		}
	}
}

func (m *Manager) eject(w *server.World, pos, d protocol.BlockPos, it protocol.ItemStack) {
	at := pos.Center().Add(protocol.Vec3{X: 0.7 * float64(d.X), Y: 0.7 * float64(d.Y), Z: 0.7 * float64(d.Z)})
	if m.Drop != nil {
		m.Drop(w, at, it)
	}
}

var projectiles = map[string]bool{"arrow": true, "spectral_arrow": true, "tipped_arrow": true, "snowball": true, "egg": true}

// use1 is what a dispenser does with one item of the stack.
func (m *Manager) use1(w *server.World, pos, front, d protocol.BlockPos, b *block, it *protocol.ItemStack) {
	name := mcdata.ItemName(it.ID)
	ahead := w.Block(front)
	there := mcdata.BlockName(ahead)
	free := ahead == 0 || there == "water" || there == "lava" || there == "fire"
	// keep puts what is left of a used item back.
	keep := func(left protocol.ItemStack) {
		take(it)
		if it.Empty() {
			*it = left
			return
		}
		slots := make([]*protocol.ItemStack, len(b.items))
		for i := range slots {
			slots[i] = &b.items[i]
		}
		if insert(&left, slots, 1) == 0 {
			m.eject(w, pos, d, left)
		}
	}
	bucket := protocol.Stack(mcdata.ItemID("bucket"), 1)
	switch {
	case name == "tnt":
		if w.PrimeTNT(front) {
			take(it)
		}
		return
	case name == "flint_and_steel":
		switch {
		case there == "tnt":
			if w.PrimeTNT(front) {
				w.SetBlock(front, 0)
			}
		case ahead == 0:
			w.SetBlock(front, mcdata.State("fire"))
		}
		return
	case (name == "water_bucket" || name == "lava_bucket") && free:
		w.SetBlock(front, mcdata.State(strings.TrimSuffix(name, "_bucket")))
		keep(bucket)
		return
	case name == "powder_snow_bucket" && free:
		w.SetBlock(front, mcdata.State("powder_snow"))
		keep(bucket)
		return
	case name == "bucket" && (there == "water" || there == "lava") && mcdata.Property(ahead, "level") == "0",
		name == "bucket" && there == "powder_snow":
		w.SetBlock(front, 0)
		keep(protocol.Stack(mcdata.ItemID(there+"_bucket"), 1))
		return
	case strings.HasSuffix(name, "shulker_box") && ahead == 0:
		if state, ok := mcdata.ItemBlock(it.ID); ok {
			w.SetBlock(front, state)
			take(it)
			return
		}
	case projectiles[name]:
		shoot(w, pos, d, name)
		take(it)
		return
	}
	m.eject(w, pos, d, take(it))
}

// shoot launches an arrow, snowball or egg.
func shoot(w *server.World, pos, d protocol.BlockPos, name string) {
	dir := protocol.Vec3{X: float64(d.X), Y: float64(d.Y), Z: float64(d.Z)}
	at := pos.Center().Add(dir.Mul(0.7))
	kind, gravity := name, 0.05
	arrow := strings.HasSuffix(name, "arrow")
	if name == "tipped_arrow" {
		kind = "arrow"
	}
	if !arrow {
		gravity = 0.03
	}
	e := server.NewEntity(kind, protocol.Location{Vec3: at})
	e.Physics = server.ProjectilePhysics(gravity, 0.99)
	e.Lifetime = 1200
	e.OnHitBlock = func(e *server.Entity, _ world.Hit) {
		if arrow {
			e.Physics = nil // stuck, where it may hold a button
			return
		}
		e.Remove()
	}
	e.OnHitEntity = func(e, target *server.Entity) {
		if arrow {
			target.Damage(2, e)
		}
		e.Remove()
	}
	w.Spawn(e)
	dir.Y += 0.1
	e.SetVelocity(dir.Mul(1.1))
}

// craft makes what the grid of a crafter holds and throws it out.
func (m *Manager) craft(r *room, w *server.World, pos protocol.BlockPos, b *block, d, front protocol.BlockPos) {
	recipe, result, ok := match(b.items)
	if !ok {
		w.Sound("block.crafter.fail", pos.Center(), 1, 1)
		return
	}
	var out []protocol.ItemStack
	out = append(out, result)
	for i := range b.items {
		if b.items[i].Empty() {
			continue
		}
		switch mcdata.ItemName(take(&b.items[i]).ID) {
		case "water_bucket", "lava_bucket", "milk_bucket":
			out = append(out, protocol.Stack(mcdata.ItemID("bucket"), 1))
		case "honey_bottle", "dragon_breath":
			if recipe != "minecraft:bottle" {
				out = append(out, protocol.Stack(mcdata.ItemID("glass_bottle"), 1))
			}
		}
	}
	to := r.view(w, front)
	for _, it := range out {
		for to != nil && !it.Empty() {
			if insert(&it, to, 1) == 0 {
				break
			}
		}
		if !it.Empty() {
			m.eject(w, pos, d, it)
		}
	}
	w.Sound("block.crafter.craft", pos.Center(), 1, 1)
	m.touched(r, w, pos)
	if to != nil {
		m.touched(r, w, front)
	}
}

// match finds the recipe of a 3x3 grid.
func match(grid []protocol.ItemStack) (id string, result protocol.ItemStack, ok bool) {
	if len(grid) != 9 {
		return "", result, false
	}
	var names [9]string
	x0, y0, x1, y1, n := 3, 3, -1, -1, 0
	for i, it := range grid {
		if it.Empty() {
			continue
		}
		names[i] = mcdata.ItemName(it.ID)
		x0, y0, x1, y1 = min(x0, i%3), min(y0, i/3), max(x1, i%3), max(y1, i/3)
		n++
	}
	if n == 0 {
		return "", result, false
	}
	accepts := func(in mcdata.Ingredient, name string) bool {
		if len(in) == 0 {
			return name == ""
		}
		return slices.ContainsFunc(in, func(s string) bool { return strings.TrimPrefix(s, "minecraft:") == name })
	}
	for _, r := range mcdata.Recipes() {
		var fits bool
		switch r.Type {
		case mcdata.Shaped:
			if r.Width != x1-x0+1 || r.Height != y1-y0+1 {
				continue
			}
			for _, mirrored := range []bool{false, true} {
				good := true
				for y := range r.Height {
					for x := range r.Width {
						at := x
						if mirrored {
							at = r.Width - 1 - x
						}
						good = good && accepts(r.Ingredients[y*r.Width+at], names[(y0+y)*3+x0+x])
					}
				}
				fits = fits || good
			}
		case mcdata.Shapeless:
			if len(r.Ingredients) != n {
				continue
			}
			var used [9]bool
			var place func(k int) bool
			place = func(k int) bool {
				if k == len(r.Ingredients) {
					return true
				}
				for i, name := range names {
					if name != "" && !used[i] && accepts(r.Ingredients[k], name) {
						used[i] = true
						if place(k + 1) {
							return true
						}
						used[i] = false
					}
				}
				return false
			}
			fits = place(0)
		}
		if fits {
			item, found := mcdata.LookupItem(r.Result)
			if !found {
				continue
			}
			return r.ID, protocol.Stack(item, max(1, r.Count)), true
		}
	}
	return "", result, false
}
