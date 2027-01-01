package server

import (
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// Redstone blocks that meet entities, players and the sky.

const (
	tntFuse = 80
	// Vibration frequencies of the game events a sculk sensor can tell apart.
	vibrationStep       = 1
	vibrationProjectile = 2
	vibrationActivate   = 10
	vibrationBlock      = 11
	vibrationDestroy    = 12
	vibrationPlace      = 13
)

func isArrow(e *Entity) bool {
	switch e.TypeName() {
	case "arrow", "spectral_arrow", "trident":
		return true
	}
	return false
}

// within lists the entities inside a box of the block at p, in block units.
func (w *World) within(p protocol.BlockPos, min, max protocol.Vec3) []*Entity {
	o := protocol.Vec3{X: float64(p.X), Y: float64(p.Y), Z: float64(p.Z)}
	box := world.AABB{Min: o.Add(min), Max: o.Add(max)}
	var out []*Entity
	for _, e := range w.Entities() {
		if e.dead || e.player != nil && e.player.GameMode() == protocol.Spectator ||
			e.meta.StandFlags&protocol.StandMarker != 0 || !box.Intersects(e.Box()) {
			continue
		}
		out = append(out, e)
	}
	return out
}

// touchEntities has the blocks entities are inside or stand on react.
func (w *World) touchEntities() {
	for _, e := range w.Entities() {
		if e.dead || e.player != nil && e.player.GameMode() == protocol.Spectator || e.meta.StandFlags&protocol.StandMarker != 0 {
			continue
		}
		box := e.Box()
		min, max := box.Min.Block(), box.Max.Add(protocol.Vec3{X: -1e-7, Y: -1e-7, Z: -1e-7}).Block()
		for x := min.X; x <= max.X; x++ {
			for y := min.Y; y <= max.Y; y++ {
				for z := min.Z; z <= max.Z; z++ {
					w.entityInside(protocol.BlockPos{X: x, Y: y, Z: z}, e)
				}
			}
		}
		if e.onGround {
			w.stepOn(e.loc.Add(protocol.Vec3{Y: -.2}).Block(), e)
		}
	}
}

func (w *World) entityInside(p protocol.BlockPos, e *Entity) {
	s := w.Block(p)
	if s == 0 {
		return
	}
	name := mcdata.BlockName(s)
	switch {
	case isPlate(name):
		if w.ownSignal(p, s, name) == 0 {
			w.checkPlate(p, s, name, 0)
		}
	case isButton(name):
		if isArrow(e) && !is(s, "powered") {
			w.checkButton(p, s, name)
		}
	case name == "tripwire":
		if !is(s, "powered") && !w.hasTick(p, name) {
			w.checkTripwire(p, s)
		}
	case name == "detector_rail":
		if !is(s, "powered") {
			w.checkDetectorRail(p, s)
		}
	case name == "big_dripleaf":
		if e.onGround && mcdata.Property(s, "tilt") == "none" && !w.powered(p) {
			w.tilt(p, s, "unstable", 10)
		}
	}
}

func (w *World) stepOn(p protocol.BlockPos, e *Entity) {
	s := w.Block(p)
	switch name := mcdata.BlockName(s); name {
	case "redstone_ore", "deepslate_redstone_ore":
		w.lightOre(p, s)
	case "sculk_sensor", "calibrated_sculk_sensor":
		w.vibrateSensor(p, s, vibrationStep, 0)
	}
}

// lightOre lights stepped or hit redstone ore for a while.
func (w *World) lightOre(p protocol.BlockPos, s uint16) {
	if !is(s, "lit") && w.change(p, with(s, "lit", true), updateAll) {
		// In the game it goes out on a random tick, about a minute later.
		w.schedule(p, mcdata.BlockName(s), 1+int(rand.ExpFloat64()*1365), priorityNormal)
	}
}

func (w *World) checkPlate(p protocol.BlockPos, s uint16, name string, old int) {
	living := name == "stone_pressure_plate" || name == "polished_blackstone_pressure_plate"
	count := 0
	for _, e := range w.within(p, protocol.Vec3{X: 1. / 16, Z: 1. / 16}, protocol.Vec3{X: 15. / 16, Y: .25, Z: 15. / 16}) {
		if !living || e.player != nil || e.living() {
			count++
		}
	}
	signal, weight, delay := 0, 0, 20
	switch name {
	case "light_weighted_pressure_plate":
		weight, delay = 15, 10
	case "heavy_weighted_pressure_plate":
		weight, delay = 150, 10
	}
	var next uint16
	if weight > 0 {
		signal = int(math.Ceil(float64(min(count, weight)) / float64(weight) * maxPower))
		next = withInt(s, "power", signal)
	} else {
		if count > 0 {
			signal = maxPower
		}
		next = with(s, "powered", count > 0)
	}
	if signal != old {
		if !w.change(p, next, updateClients) {
			return
		}
		w.updateAndBelow(p, name)
		suffix := "off"
		if signal > 0 {
			suffix = "on"
		}
		if signal == 0 || old == 0 {
			w.Sound("block.stone_pressure_plate.click_"+suffix, p.Center(), .3, .6)
		}
	}
	if signal > 0 {
		w.schedule(p, name, delay, priorityNormal)
	}
}

func buttonTicks(name string) int {
	if name == "stone_button" || name == "polished_blackstone_button" {
		return 20
	}
	return 30
}

// checkButton presses or releases a button according to the arrows in it;
// only wooden ones feel them.
func (w *World) checkButton(p protocol.BlockPos, s uint16, name string) {
	arrow := false
	if buttonTicks(name) == 30 {
		for _, e := range w.within(p, protocol.Vec3{X: .25, Y: 0, Z: .25}, protocol.Vec3{X: .75, Y: 1, Z: .75}) {
			arrow = arrow || isArrow(e)
		}
	}
	if arrow != is(s, "powered") {
		if w.change(p, with(s, "powered", arrow), updateAll) {
			w.updateConnected(p, s, name)
			w.Sound("block.stone_button.click_"+map[bool]string{true: "on", false: "off"}[arrow], p.Center(), .3, .6)
		}
	}
	if arrow {
		w.schedule(p, name, buttonTicks(name), priorityNormal)
	}
}

func (w *World) checkDetectorRail(p protocol.BlockPos, s uint16) {
	const name = "detector_rail"
	if mcdata.BlockName(s) != name || !w.holdsRigid(down.from(p)) {
		return
	}
	cart := false
	for _, e := range w.within(p, protocol.Vec3{X: .2, Z: .2}, protocol.Vec3{X: .8, Y: .8, Z: .8}) {
		cart = cart || strings.HasSuffix(e.TypeName(), "minecart")
	}
	if cart != is(s, "powered") {
		n := with(s, "powered", cart)
		if !w.change(p, n, updateAll) {
			return
		}
		r := w.railAt(p)
		for _, q := range r.links {
			if w.isRailAt(q) {
				w.neighborChangedAt(q, mcdata.BlockName(w.Block(q)))
			}
		}
		w.updateAndBelow(p, name)
	}
	if cart {
		w.schedule(p, name, 20, priorityNormal)
	}
	w.updateOutputSignal(p, name)
}

func (w *World) checkTripwire(p protocol.BlockPos, s uint16) {
	top := 8. / 16
	if is(s, "attached") {
		top = 2.5 / 16
	}
	on := len(w.within(p, protocol.Vec3{}, protocol.Vec3{X: 1, Y: top, Z: 1})) > 0
	was := is(s, "powered")
	if on != was {
		s = with(s, "powered", on)
		w.change(p, s, updateAll)
		w.updateTripwireHooks(p, s)
	}
	if on {
		w.schedule(p, "tripwire", 10, priorityNormal)
	} else if was {
		w.schedule(p, "tripwire", 1, priorityNormal)
	}
}

const maxTripwire = 42

func (w *World) updateTripwireHooks(p protocol.BlockPos, s uint16) {
	for _, d := range []direction{south, west} {
		for i := int32(1); i < maxTripwire; i++ {
			q := p.Add(d.x*i, 0, d.z*i)
			b := w.Block(q)
			if mcdata.BlockName(b) == "tripwire_hook" {
				if faceOf(b) == d.opposite() {
					w.calculateHook(q, b, false, true, int(i), s)
				}
				break
			}
			if mcdata.BlockName(b) != "tripwire" {
				break
			}
		}
	}
}

func (w *World) notifyHook(p protocol.BlockPos, d direction) {
	w.updateNeighborsAt(p, "tripwire_hook")
	w.updateNeighborsAt(d.opposite().from(p), "tripwire_hook")
}

// calculateHook works out the wire of a hook; source, if positive, is the
// distance of a wire whose state is changing to changed.
func (w *World) calculateHook(p protocol.BlockPos, s uint16, destroyed, update bool, source int, changed uint16) {
	d := faceOf(s)
	wasAttached, wasPowered := is(s, "attached"), is(s, "powered")
	attached, powered, receiver := !destroyed, false, 0
	var wires [maxTripwire]uint16
	at := func(i int) protocol.BlockPos { return p.Add(d.x*int32(i), 0, d.z*int32(i)) }
	for i := 1; i < maxTripwire; i++ {
		b := w.Block(at(i))
		if mcdata.BlockName(b) == "tripwire_hook" {
			if faceOf(b) == d.opposite() {
				receiver = i
			}
			break
		}
		if mcdata.BlockName(b) != "tripwire" && i != source {
			attached = false
			continue
		}
		if i == source && changed != 0 {
			b = changed
		}
		armed := !is(b, "disarmed")
		powered = powered || armed && is(b, "powered")
		wires[i] = b
		if i == source {
			w.schedule(p, "tripwire_hook", 10, priorityNormal)
			attached = attached && armed
		}
	}
	attached = attached && receiver > 1
	powered = powered && attached
	hook := with(with(mcdata.State("tripwire_hook"), "attached", attached), "powered", powered)
	emit := func(q protocol.BlockPos) {
		switch {
		case powered && !wasPowered:
			w.Sound("block.tripwire.click_on", q.Center(), .4, .6)
		case !powered && wasPowered:
			w.Sound("block.tripwire.click_off", q.Center(), .4, .5)
		case attached && !wasAttached:
			w.Sound("block.tripwire.attach", q.Center(), .4, .7)
		case !attached && wasAttached:
			w.Sound("block.tripwire.detach", q.Center(), .4, 1.2)
		}
	}
	if receiver > 0 {
		q, back := at(receiver), d.opposite()
		w.change(q, mcdata.With(hook, "facing", back.name), updateAll)
		w.notifyHook(q, back)
		if mcdata.BlockName(w.Block(p)) != "tripwire_hook" {
			w.removeHook(p, hook)
			return
		}
		emit(q)
	}
	emit(p)
	if !destroyed {
		w.change(p, mcdata.With(hook, "facing", d.name), updateAll)
		if update {
			w.notifyHook(p, d)
		}
	}
	if wasAttached != attached {
		for i := 1; i < receiver; i++ {
			if wires[i] == 0 {
				continue
			}
			if n := mcdata.BlockName(w.Block(at(i))); n == "tripwire" || n == "tripwire_hook" {
				w.change(at(i), with(wires[i], "attached", attached), updateAll)
			}
		}
	}
}

func (w *World) removeHook(p protocol.BlockPos, s uint16) {
	attached, powered := is(s, "attached"), is(s, "powered")
	if attached || powered {
		w.calculateHook(p, s, true, false, -1, 0)
	}
	if powered {
		w.notifyHook(p, faceOf(s))
	}
}

// PulseLectern emits the pulse of a page turned. World goroutine.
func (w *World) PulseLectern(p protocol.BlockPos) {
	if s := w.Block(p); w.redstoneOn() && mcdata.BlockName(s) == "lectern" {
		w.powerLectern(p, s, true)
		w.schedule(p, "lectern", 2, priorityNormal)
		w.updateOutputSignal(p, "lectern")
	}
}

func (w *World) powerLectern(p protocol.BlockPos, s uint16, on bool) {
	w.change(p, with(s, "powered", on), updateAll)
	w.updateNeighborsAt(down.from(p), "lectern")
}

// SetChestViewers tells how many players have the trapped chest at p open,
// which is what it emits. World goroutine.
func (w *World) SetChestViewers(p protocol.BlockPos, n int) {
	if !w.redstoneOn() || mcdata.BlockName(w.Block(p)) != "trapped_chest" {
		return
	}
	r := w.redstoneState()
	if r.viewers[p] == n {
		return
	}
	r.viewers[p] = n
	w.updateAndBelow(p, "trapped_chest")
}

var instrumentsBelow = map[string]string{}
var instrumentEnds []struct{ end, instrument string }

func init() {
	for instrument, names := range map[string]string{
		"basedrum": "stone granite polished_granite diorite polished_diorite andesite polished_andesite cobblestone bedrock obsidian netherrack basalt polished_basalt end_stone quartz_block chiseled_quartz_block quartz_pillar prismarine terracotta coal_block smooth_stone purpur_block purpur_pillar magma_block blackstone tuff calcite dripstone_block deepslate spawner furnace smoker blast_furnace dispenser dropper observer stonecutter enchanting_table ender_chest respawn_anchor",
		"snare":    "sand red_sand gravel suspicious_sand suspicious_gravel heavy_core",
		"hat":      "glass glass_pane tinted_glass beacon sea_lantern conduit",
		"bell":     "gold_block", "iron_xylophone": "iron_block", "flute": "clay", "cow_bell": "soul_sand", "pling": "glowstone",
		"didgeridoo": "pumpkin", "bit": "emerald_block", "banjo": "hay_block", "xylophone": "bone_block",
		"chime": "packed_ice brittle_ice",
		"bass":  "note_block bookshelf chiseled_bookshelf chest trapped_chest crafting_table jukebox daylight_detector loom barrel cartography_table fletching_table lectern smithing_table campfire soul_campfire composter bee_nest beehive bamboo_block mangrove_roots brown_mushroom_block red_mushroom_block mushroom_stem",
	} {
		for _, n := range strings.Fields(names) {
			instrumentsBelow[n] = instrument
		}
	}
	// Families of blocks, in the order they are tried.
	for _, f := range []string{"_wool:guitar", "_concrete_powder:snare", "_stained_glass:hat", "_stained_glass_pane:hat",
		"_ore:basedrum", "_bricks:basedrum", "sandstone:basedrum", "_terracotta:basedrum", "_concrete:basedrum",
		"_coral_block:basedrum", "_nylium:basedrum", "_planks:bass", "_log:bass", "_wood:bass", "_stem:bass",
		"_hyphae:bass", "_sign:bass", "_fence:bass", "_fence_gate:bass", "_shelf:bass", "_banner:bass"} {
		end, instrument, _ := strings.Cut(f, ":")
		instrumentEnds = append(instrumentEnds, struct{ end, instrument string }{end, instrument})
	}
}

// withInstrument gives a note block the sound of the head above it, or of the
// block below.
func (w *World) withInstrument(p protocol.BlockPos, s uint16) uint16 {
	head := map[string]string{"skeleton_skull": "skeleton", "wither_skeleton_skull": "wither_skeleton",
		"zombie_head": "zombie", "player_head": "custom_head", "creeper_head": "creeper", "dragon_head": "dragon",
		"piglin_head": "piglin"}
	if h, ok := head[mcdata.BlockName(w.Block(up.from(p)))]; ok {
		return mcdata.With(s, "instrument", h)
	}
	below := mcdata.BlockName(w.Block(down.from(p)))
	instrument, ok := instrumentsBelow[below]
	if !ok {
		instrument = "harp"
		// Doors, trapdoors, plates and fences of wood.
		wooden := mcdata.Hardness(w.Block(down.from(p))) >= 0
		for _, f := range instrumentEnds {
			if strings.HasSuffix(below, f.end) && wooden && !strings.Contains(below, "nether_brick_fence") {
				instrument = f.instrument
				break
			}
		}
	}
	return mcdata.With(s, "instrument", instrument)
}

func isHead(instrument string) bool {
	switch instrument {
	case "skeleton", "wither_skeleton", "zombie", "custom_head", "creeper", "dragon", "piglin":
		return true
	}
	return false
}

// playNote sounds a note block that has air above, through a block event.
func (w *World) playNote(p protocol.BlockPos, s uint16) {
	if isHead(mcdata.Property(s, "instrument")) || w.Block(up.from(p)) == 0 {
		w.blockEvent(p, "note_block", 0, 0)
		w.Vibrate(p, vibrationActivate)
	}
}

func (w *World) soundNote(p protocol.BlockPos, s uint16) {
	ev := &NoteEvent{World: w, Pos: p, Instrument: mcdata.Property(s, "instrument"), Note: prop(s, "note")}
	if ask(&w.s.Hooks.NoteBlock, ev); ev.Cancelled {
		return
	}
	sound, pitch := "block.note_block."+ev.Instrument, float32(math.Pow(2, float64(ev.Note-12)/12))
	if isHead(ev.Instrument) {
		head := ev.Instrument
		pitch = 1
		switch head {
		case "custom_head": // its sound is in the skull, which is not kept
			return
		case "dragon":
			head = "ender_dragon"
		}
		sound = "block.note_block.imitate." + head
	}
	w.Sound(sound, p.Center(), 3, pitch)
}

func (w *World) ring(p protocol.BlockPos, s uint16) {
	w.blockEvent(p, "bell", 1, int(faceOf(s).face))
}

// ringsFrom reports a click or projectile hitting a bell where it can swing.
func ringsFrom(s uint16, face protocol.Face, height float64) bool {
	if face == protocol.FaceTop || face == protocol.FaceBottom || height > .8124 {
		return false
	}
	side := directions[int(face)]
	switch mcdata.Property(s, "attachment") {
	case "floor":
		return faceOf(s).sameAxis(side)
	case "ceiling":
		return true
	}
	return !faceOf(s).sameAxis(side)
}

func (w *World) triggerEvent(p protocol.BlockPos, s uint16, name string, a, b int) {
	switch name {
	case "piston", "sticky_piston":
		w.triggerPiston(p, s, name, a, b)
	case "note_block":
		w.soundNote(p, s)
	case "bell":
		w.Broadcast(&protocol.BlockAction{Pos: p, A: byte(a), B: byte(b), Block: mcdata.BlockID(s)})
		w.Sound("block.bell.use", p.Center(), 2, 1)
	}
}

func (w *World) doorSound(p protocol.BlockPos, name string, open bool) {
	kind := "wooden"
	switch {
	case strings.HasPrefix(name, "iron_"):
		kind = "iron"
	case strings.Contains(name, "copper_"):
		kind = "copper"
	case strings.HasPrefix(name, "crimson_") || strings.HasPrefix(name, "warped_"):
		kind = "nether_wood"
	case strings.HasPrefix(name, "bamboo_"):
		kind = "bamboo_wood"
	case strings.HasPrefix(name, "cherry_"):
		kind = "cherry_wood"
	}
	what := "door"
	switch {
	case strings.HasSuffix(name, "_trapdoor"):
		what = "trapdoor"
	case strings.HasSuffix(name, "_fence_gate"):
		what = "fence_gate"
		if kind == "wooden" {
			w.Sound("block.fence_gate."+openClose(open), p.Center(), 1, 1)
			return
		}
	}
	w.Sound("block."+kind+"_"+what+"."+openClose(open), p.Center(), 1, 1)
}

func openClose(open bool) string {
	if open {
		return "open"
	}
	return "close"
}

// PrimeTNT spawns lit TNT at p, as dispensers do; false if a hook refused.
// World goroutine.
func (w *World) PrimeTNT(p protocol.BlockPos) bool { return w.primed(p, tntFuse) }

// prime lights the TNT at p.
func (w *World) prime(p protocol.BlockPos) {
	if w.primed(p, tntFuse) {
		w.setState(p, 0, updateAll)
	}
}

// primed spawns lit TNT at p, unless a hook keeps the block.
func (w *World) primed(p protocol.BlockPos, fuse int) bool {
	ev := &TNTEvent{World: w, Pos: p, Fuse: fuse}
	if ask(&w.s.Hooks.TNT, ev); ev.Cancelled {
		return false
	}
	loc := protocol.At(float64(p.X)+.5, float64(p.Y), float64(p.Z)+.5)
	e := NewEntity("tnt", loc)
	e.Invulnerable = true
	e.Physics = &Physics{Gravity: .04, Drag: .02}
	left := ev.Fuse
	e.Tick = func(e *Entity) {
		if left--; left <= 0 {
			at := e.loc.Vec3.Add(protocol.Vec3{Y: .0625})
			e.Remove()
			w.explode(at, items.PowerTNT)
		}
	}
	w.Spawn(e)
	w.Sound("entity.tnt.primed", loc.Vec3, 1, 1)
	return true
}

// explode breaks blocks and hurts what is around, as TNT does.
func (w *World) explode(center protocol.Vec3, power float64) {
	w.Sound("entity.generic.explode", center, 4, 1)
	broken := items.Blast(w, center, power, rand.Float64, func(p protocol.BlockPos) bool {
		return mcdata.Hardness(w.Block(p)) >= 0
	})
	for _, e := range w.Entities() {
		if e.dead {
			continue
		}
		to := e.loc.Add(protocol.Vec3{Y: .5}).Sub(center)
		dist := math.Sqrt(to.X*to.X + to.Y*to.Y + to.Z*to.Z)
		damage, impact := items.ExplosionDamage(power, dist, 1)
		if damage > 0 {
			e.Damage(float32(damage), nil)
		}
		if impact > 0 && dist > 0 {
			e.SetVelocity(e.vel.Add(to.Normalize().Mul(impact)))
		}
	}
	for _, p := range broken {
		s := w.Block(p)
		switch mcdata.BlockName(s) {
		case "air":
		case "tnt":
			if w.primed(p, items.ChainFuse(rand.Float64())) {
				w.setState(p, 0, updateAll)
			}
		default:
			if rand.Float64() < 1/power {
				w.dropBlock(p, s)
			}
			w.setState(p, 0, updateAll)
		}
	}
}

// hitBlock is a projectile striking a block.
func (w *World) hitBlock(hit world.Hit, e *Entity) {
	if !w.redstoneOn() {
		return
	}
	p := hit.Pos
	s := w.Block(p)
	w.Vibrate(p, vibrationProjectile)
	switch name := mcdata.BlockName(s); {
	case name == "target":
		dx := math.Abs(hit.Point.X - math.Floor(hit.Point.X) - .5)
		dy := math.Abs(hit.Point.Y - math.Floor(hit.Point.Y) - .5)
		dz := math.Abs(hit.Point.Z - math.Floor(hit.Point.Z) - .5)
		var off float64
		switch hit.Face {
		case protocol.FaceTop, protocol.FaceBottom:
			off = math.Max(dx, dz)
		case protocol.FaceNorth, protocol.FaceSouth:
			off = math.Max(dx, dy)
		default:
			off = math.Max(dy, dz)
		}
		power := max(1, int(math.Ceil(maxPower*max(0, min(1, (.5-off)/.5)))))
		ticks := 8
		if isArrow(e) {
			ticks = 20
		}
		if !w.hasTick(p, name) {
			w.change(p, withInt(s, "power", power), updateAll)
			w.schedule(p, name, ticks, priorityNormal)
		}
	case name == "bell":
		if ringsFrom(s, hit.Face, hit.Point.Y-float64(p.Y)) {
			w.ring(p, s)
		}
	case name == "tnt":
		if e.meta.Flags&protocol.FlagFire != 0 {
			w.prime(p)
		}
	case isButton(name):
		if !is(s, "powered") {
			w.checkButton(p, s, name)
		}
	case name == "redstone_ore" || name == "deepslate_redstone_ore":
		w.lightOre(p, s)
	}
}

// Vibrate makes the sculk sensors around pos feel an event of a frequency (1
// to 15, as in the game). World goroutine.
func (w *World) Vibrate(pos protocol.BlockPos, frequency int) {
	if !w.redstoneOn() {
		return
	}
	const reach = 16
	r := w.redstoneState()
	for cx := (pos.X - reach) >> 4; cx <= (pos.X+reach)>>4; cx++ {
		for cz := (pos.Z - reach) >> 4; cz <= (pos.Z+reach)>>4; cz++ {
			w.findSensors(world.ChunkPos{X: cx, Z: cz})
		}
	}
	var near []protocol.BlockPos
	for q := range r.sensors {
		if abs(q.X-pos.X) <= reach && abs(q.Y-pos.Y) <= reach && abs(q.Z-pos.Z) <= reach {
			near = append(near, q)
		}
	}
	for _, q := range javaHashOrder(near) {
		s := w.Block(q)
		if !strings.HasSuffix(mcdata.BlockName(s), "sculk_sensor") {
			delete(r.sensors, q)
			continue
		}
		d := q.Center().Sub(pos.Center())
		w.vibrateSensor(q, s, frequency, math.Sqrt(d.X*d.X+d.Y*d.Y+d.Z*d.Z))
	}
}

func abs(v int32) int32 { return max(v, -v) }

// findSensors notes the sensors a chunk already had, the first time it is
// needed; those placed later note themselves.
func (w *World) findSensors(c world.ChunkPos) {
	r := w.redstoneState()
	if r.searched[c] {
		return
	}
	r.searched[c] = true
	for y := range int32(world.Height) {
		for i := range int32(256) {
			q := protocol.BlockPos{X: c.X<<4 + i&15, Y: y, Z: c.Z<<4 + i>>4}
			if s := w.Block(q); s != 0 && strings.HasSuffix(mcdata.BlockName(s), "sculk_sensor") {
				r.sensors[q] = true
			}
		}
	}
}

func (w *World) vibrateSensor(p protocol.BlockPos, s uint16, frequency int, dist float64) {
	calibrated := mcdata.BlockName(s) == "calibrated_sculk_sensor"
	reach := 8.
	if calibrated {
		reach = 16
	}
	if dist > reach || mcdata.Property(s, "sculk_sensor_phase") != "inactive" {
		return
	}
	// The vibration travels a block a tick.
	w.After(max(1, int(dist)), func() {
		s := w.Block(p)
		name := mcdata.BlockName(s)
		if !strings.HasSuffix(name, "sculk_sensor") || mcdata.Property(s, "sculk_sensor_phase") != "inactive" {
			return
		}
		ticks := 30
		if calibrated {
			ticks = 10
			back := faceOf(s).opposite()
			if only := w.signalAt(back.from(p), back); only > 0 && only != frequency {
				return
			}
		}
		power := max(1, maxPower-int(math.Floor(maxPower/reach*dist)))
		w.redstoneState().sculk[p] = frequency
		if !w.change(p, withInt(mcdata.With(s, "sculk_sensor_phase", "active"), "power", power), updateAll) {
			return
		}
		w.schedule(p, name, ticks, priorityNormal)
		w.updateAndBelow(p, name)
		w.updateOutputSignal(p, name)
		w.Sound("block.sculk_sensor.clicking", p.Center(), 1, 1)
	})
}

func (w *World) tickSculk(p protocol.BlockPos, s uint16, name string) {
	switch mcdata.Property(s, "sculk_sensor_phase") {
	case "active":
		w.change(p, withInt(mcdata.With(s, "sculk_sensor_phase", "cooldown"), "power", 0), updateAll)
		w.schedule(p, name, 10, priorityNormal)
		w.updateAndBelow(p, name)
	case "cooldown":
		w.change(p, mcdata.With(s, "sculk_sensor_phase", "inactive"), updateAll)
	}
}

func (w *World) tilt(p protocol.BlockPos, s uint16, to string, ticks int) {
	if w.change(p, mcdata.With(s, "tilt", to), updateClients) && ticks > 0 {
		w.schedule(p, "big_dripleaf", ticks, priorityNormal)
	}
}

func (w *World) tickDripleaf(p protocol.BlockPos, s uint16) {
	switch {
	case w.powered(p):
		w.tilt(p, s, "none", 0)
	case mcdata.Property(s, "tilt") == "unstable":
		w.tilt(p, s, "partial", 10)
	case mcdata.Property(s, "tilt") == "partial":
		w.tilt(p, s, "full", 100)
	default:
		w.tilt(p, s, "none", 0)
	}
}

// sunAngle is how far round the sun is, in radians from noon.
func (w *World) sunAngle() float64 {
	d := math.Mod(float64(w.Time())/DayLength-.25+1, 1)
	e := .5 - math.Cos(d*math.Pi)/2
	return (d*2 + e) / 3 * 2 * math.Pi
}

// daylight is the signal of a daylight detector at p.
func (w *World) daylight(p protocol.BlockPos, s uint16) int {
	sky := 15
	if y := int(p.Y); y >= 0 && y < world.Height {
		light := w.Blocks.Light(world.Of(p))
		if a, _ := light.Section(y >> 4); a == nil {
			sky = 0
		} else {
			i := (y&15)<<8 | int(p.Z&15)<<4 | int(p.X&15)
			sky = int(a[i/2] >> (i % 2 * 4) & 15)
		}
	}
	angle := w.sunAngle()
	bright := .5 + 2*max(-.25, min(.25, math.Cos(angle)))
	weather := w.Weather()
	if weather != Clear {
		bright *= 1 - 5./16
		if weather == Thunder {
			bright *= 1 - 5./16
		}
	}
	target := sky - int((1-bright)*11)
	switch {
	case is(s, "inverted"):
		target = maxPower - target
	case target > 0:
		offset := 0.
		if angle >= math.Pi {
			offset = 2 * math.Pi
		}
		target = int(math.Round(float64(target) * math.Cos(angle+(offset-angle)*.2)))
	}
	return max(0, min(maxPower, target))
}

func (w *World) updateDaylight(p protocol.BlockPos, s uint16) {
	if want := w.daylight(p, s); want != prop(s, "power") {
		w.change(p, withInt(s, "power", want), updateAll)
	}
}

func (w *World) tickDetectors() {
	var list []protocol.BlockPos
	for p := range w.red.detectors {
		list = append(list, p)
	}
	for _, p := range javaHashOrder(list) {
		if s := w.Block(p); mcdata.BlockName(s) == "daylight_detector" {
			w.updateDaylight(p, s)
		} else {
			delete(w.red.detectors, p)
		}
	}
}

// placedState is a block placed by hand, fitted to the circuit around it.
func (w *World) placedState(p protocol.BlockPos, s uint16, yaw float32) uint16 {
	name := mcdata.BlockName(s)
	ahead := [4]direction{south, west, north, east}[int(math.Floor(float64(yaw)/90+.5))&3]
	switch {
	case name == "redstone_wire":
		return w.wireState(p, crossWire())
	case name == "redstone_lamp":
		return with(s, "lit", w.powered(p))
	case name == "repeater" || name == "comparator":
		s = mcdata.With(s, "facing", ahead.opposite().name)
		if name == "repeater" {
			s = with(s, "locked", w.locked(p, s))
		}
	case isDoor(name):
		on := w.powered(p) || w.powered(up.from(p))
		return with(with(s, "powered", on), "open", on)
	case strings.HasSuffix(name, "_trapdoor"):
		if w.powered(p) {
			return with(with(s, "powered", true), "open", true)
		}
	case strings.HasSuffix(name, "_fence_gate"):
		on, side := w.powered(p), faceOf(s).clockwise()
		wall := strings.HasSuffix(mcdata.BlockName(w.Block(side.from(p))), "_wall") ||
			strings.HasSuffix(mcdata.BlockName(w.Block(side.opposite().from(p))), "_wall")
		return with(with(with(s, "powered", on), "open", on), "in_wall", wall)
	case name == "note_block":
		return w.withInstrument(p, s)
	case isRail(name):
		shape := "north_south"
		if ahead == east || ahead == west {
			shape = "east_west"
		}
		return mcdata.With(s, "shape", shape)
	}
	return s
}

// afterPlaced does what only placing by hand does.
func (w *World) afterPlaced(p protocol.BlockPos) {
	if !w.redstoneOn() {
		return
	}
	s := w.Block(p)
	name := mcdata.BlockName(s)
	w.Vibrate(p, vibrationPlace)
	switch {
	case isDiode(name):
		on := false
		if name == "repeater" {
			on = w.diodeInput(p, s) > 0
		} else {
			_, on = w.comparatorOutput(p, s)
		}
		if on {
			w.schedule(p, name, 1, priorityNormal)
		}
	case name == "piston" || name == "sticky_piston":
		w.checkPiston(p, s, name)
	case isDoor(name) && mcdata.Property(s, "half") == "lower":
		if above := up.from(p); w.Block(above) == 0 {
			w.setState(above, mcdata.With(s, "half", "upper"), updateAll)
		}
	case name == "daylight_detector":
		w.updateDaylight(p, s)
	}
}

// useRedstone handles a click on something redstone; false if there is none.
func (p *Player) useRedstone(click *protocol.PlayerPlace) bool {
	w := p.Entity.world
	if !w.redstoneOn() || p.protected() || p.GameMode() == protocol.Spectator {
		return false
	}
	at := click.Pos
	s := w.Block(at)
	name := mcdata.BlockName(s)
	toggle := func(prop string) uint16 { return with(s, prop, !is(s, prop)) }
	wood := !strings.HasPrefix(name, "iron_")
	var n uint16
	switch {
	case name == "lever":
		n = toggle("powered")
	case isButton(name):
		n = with(s, "powered", true)
	case name == "repeater":
		n = withInt(s, "delay", prop(s, "delay")%4+1)
	case name == "comparator":
		mode := "subtract"
		if mcdata.Property(s, "mode") == mode {
			mode = "compare"
		}
		n = mcdata.With(s, "mode", mode)
	case name == "daylight_detector":
		n = toggle("inverted")
	case name == "note_block":
		n = mcdata.With(s, "note", strconv.Itoa((prop(s, "note")+1)%25))
	case name == "bell":
		if !ringsFrom(s, click.Face, click.Cursor.Y) {
			return false
		}
		n = s
	case name == "redstone_wire":
		// A cross and a dot turn into one another.
		switch sides(s) {
		case 4:
			n = w.wireState(at, withInt(mcdata.StateWith("redstone_wire", "north", "none", "east", "none", "south", "none", "west", "none"), "power", prop(s, "power")))
		case 0:
			n = w.wireState(at, withInt(crossWire(), "power", prop(s, "power")))
		default:
			return false
		}
		if n == s {
			return false
		}
	case wood && strings.HasSuffix(name, "_fence_gate"):
		n = toggle("open")
		ahead := [4]direction{south, west, north, east}[int(math.Floor(float64(p.loc.Yaw)/90+.5))&3]
		if is(n, "open") && faceOf(s) == ahead.opposite() {
			n = mcdata.With(n, "facing", ahead.name)
		}
	case wood && (isDoor(name) || strings.HasSuffix(name, "_trapdoor")):
		n = toggle("open")
	case name == "redstone_ore" || name == "deepslate_redstone_ore":
		w.lightOre(at, s)
		return false
	default:
		return false
	}
	// Only the main hand acts, or the other would undo it.
	if click.Hand != protocol.MainHand || isButton(name) && is(s, "powered") {
		p.Send(&protocol.BlockChange{Pos: at, State: s})
		return true
	}
	ev := &RedstoneUseEvent{Player: p, Pos: at, State: s, New: n}
	if ask(&p.s.Hooks.RedstoneUse, ev); ev.Cancelled {
		p.Send(&protocol.BlockChange{Pos: at, State: s})
		return true
	}
	n = ev.New
	w.redstoneState()
	switch {
	case name == "lever":
		w.setState(at, n, updateAll)
		w.updateConnected(at, n, name)
		w.Sound("block.lever.click", at.Center(), .3, map[bool]float32{true: .6, false: .5}[is(n, "powered")])
		w.Vibrate(at, vibrationActivate)
	case isButton(name):
		w.setState(at, n, updateAll)
		w.updateConnected(at, n, name)
		w.schedule(at, name, buttonTicks(name), priorityNormal)
		w.Sound("block.stone_button.click_on", at.Center(), .3, .6)
		w.Vibrate(at, vibrationActivate)
	case name == "comparator":
		w.setState(at, n, updateClients)
		w.Sound("block.comparator.click", at.Center(), .3, .55)
		if mcdata.BlockName(w.Block(at)) == name {
			w.refreshComparator(at, w.Block(at))
		}
	case name == "daylight_detector":
		w.setState(at, n, updateClients)
		w.updateDaylight(at, w.Block(at))
	case name == "note_block":
		w.setState(at, n, updateAll)
		w.playNote(at, w.Block(at))
	case name == "bell":
		w.ring(at, s)
	case name == "redstone_wire":
		w.setState(at, n, updateAll)
		for _, d := range horizontal {
			if q := d.from(at); linked(s, d) != linked(n, d) && conducts(w.Block(q)) {
				back := d.opposite()
				w.updateNeighborsExcept(q, name, &back)
			}
		}
	case name == "repeater":
		w.setState(at, n, updateAll)
	default: // doors, trapdoors and gates
		w.doorSound(at, name, is(n, "open"))
		w.setState(at, n, updateClients)
		w.Vibrate(at, vibrationActivate)
		if isDoor(name) {
			if other, _, ok := w.otherHalf(at, s); ok {
				p.Send(&protocol.BlockChange{Pos: other, State: w.Block(other)})
			}
		}
	}
	p.Send(&protocol.BlockChange{Pos: at, State: w.Block(at)})
	return true
}
