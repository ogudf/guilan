package server

import (
	"math"
	"slices"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

const maxPush = 12

// Events of a piston.
const (
	pistonExtend = iota
	pistonRetract
	pistonDrop // retract, leaving what it was pushing
)

// pistonPowered takes power from any side but the face, and from what touches
// the block above (quasi-connectivity).
func (w *World) pistonPowered(p protocol.BlockPos, face direction) bool {
	for _, d := range directions {
		if d != face && w.signalAt(d.from(p), d) > 0 {
			return true
		}
	}
	if w.signal(p, w.Block(p), down) > 0 {
		return true
	}
	above := up.from(p)
	for _, d := range directions {
		if d != down && w.signalAt(d.from(above), d) > 0 {
			return true
		}
	}
	return false
}

func (w *World) checkPiston(p protocol.BlockPos, s uint16, name string) {
	d := faceOf(s)
	extend, extended := w.pistonPowered(p, d), is(s, "extended")
	switch {
	case extend && !extended:
		if _, ok := w.resolvePush(p, d, true); ok {
			w.blockEvent(p, name, pistonExtend, int(d.face))
		}
	case !extend && extended:
		event := pistonRetract
		two := d.from(d.from(p))
		if m := w.redstoneState().moving[two]; m != nil && m.direction == d && m.extending &&
			(m.progress < .5 || m.ticked == w.Age()) {
			event = pistonDrop
		}
		w.blockEvent(p, name, event, int(d.face))
	}
}

func (w *World) pistonBlockAction(p protocol.BlockPos, s uint16, a, b int) {
	w.Broadcast(&protocol.BlockAction{Pos: p, A: byte(a), B: byte(b), Block: mcdata.BlockID(s)})
}

func (w *World) triggerPiston(p protocol.BlockPos, s uint16, name string, event, data int) {
	d := faceOf(s)
	sticky := name == "sticky_piston"
	extended := with(s, "extended", true)
	powered := w.pistonPowered(p, d)
	if powered && event != pistonExtend {
		w.setState(p, extended, updateClients)
		return
	}
	if !powered && event == pistonExtend {
		return
	}
	front := d.from(p)
	ev := &PistonEvent{World: w, Pos: p, Facing: d.face, Extend: event == pistonExtend, Sticky: sticky}
	if ev.Extend {
		push, ok := w.resolvePush(p, d, true)
		if !ok {
			return
		}
		ev.Blocks, ev.Broken = push.move, push.destroy
	} else if sticky && event == pistonRetract {
		if push, ok := w.resolvePush(p, d, false); ok && w.pullable(d.from(front), d) {
			ev.Blocks, ev.Broken = push.move, push.destroy
		}
	}
	if ask(&w.s.Hooks.Piston, ev); ev.Cancelled {
		return
	}
	// The client moves the blocks of its own on this.
	w.pistonBlockAction(p, s, event, data)
	kind := "normal"
	if sticky {
		kind = "sticky"
	}
	if event == pistonExtend {
		if !w.moveBlocks(p, d, true, sticky) {
			return
		}
		w.setState(p, extended, updateAll|updateByPiston)
		w.Sound("block.piston.extend", p.Center(), .5, .7)
		return
	}
	r := w.redstoneState()
	if m := r.moving[front]; m != nil {
		w.finishMoving(m)
	}
	moving := mcdata.StateWith("moving_piston", "facing", d.name, "type", kind)
	base := mcdata.With(with(s, "extended", false), "facing", d.name)
	w.setState(p, moving, updateInvisible|updateKnownShape|updateSkipSideEffects)
	w.startMoving(&movingPiston{pos: p, state: base, direction: d, source: true})
	w.updateNeighborsAt(p, "moving_piston")
	w.updateNeighbourShapes(p, moving, updateClients)
	if sticky {
		two := d.from(front)
		if m := r.moving[two]; m != nil && m.direction == d && m.extending {
			w.finishMoving(m)
		} else if event == pistonRetract && w.Block(two) != 0 && w.pullable(two, d) {
			w.moveBlocks(p, d, false, sticky)
		} else {
			w.setState(front, 0, updateAll)
		}
	} else {
		w.setState(front, 0, updateAll)
	}
	w.Sound("block.piston.contract", p.Center(), .5, .7)
}

// pullable is what a sticky piston takes back.
func (w *World) pullable(p protocol.BlockPos, d direction) bool {
	s := w.Block(p)
	name := mcdata.BlockName(s)
	return s != 0 && pushable(s, p, d.opposite(), false, d) &&
		(reaction(name) == reactNormal || name == "piston" || name == "sticky_piston")
}

type pushReaction int

const (
	reactNormal pushReaction = iota
	reactBlock               // cannot be moved
	reactPopped              // breaks
	reactPushOnly
)

var popped = map[string]bool{}

func init() {
	for _, n := range strings.Fields(`water lava suspicious_sand suspicious_gravel cobweb short_grass fern dead_bush bush
		red_shrub short_dry_grass tall_dry_grass seagrass tall_seagrass dandelion golden_dandelion torchflower poppy
		blue_orchid allium azure_bluet red_tulip orange_tulip white_tulip pink_tulip oxeye_daisy cornflower wither_rose
		lily_of_the_valley brown_mushroom red_mushroom torch wall_torch fire soul_fire redstone_wire wheat ladder lever
		redstone_torch redstone_wall_torch snow cactus cactus_flower sugar_cane soul_torch soul_wall_torch copper_torch
		copper_wall_torch carved_pumpkin jack_o_lantern cake repeater pumpkin melon attached_pumpkin_stem
		attached_melon_stem pumpkin_stem melon_stem vine glow_lichen resin_clump lily_pad nether_wart dragon_egg cocoa
		shelf_mushroom tripwire_hook tripwire carrots potatoes comparator sunflower lilac rose_bush peony tall_grass
		large_fern chorus_plant chorus_flower torchflower_crop pitcher_crop pitcher_plant beetroots brittle_ice
		structure_void kelp kelp_plant turtle_egg sea_pickle bamboo_sapling bamboo bubble_column scaffolding bell
		lantern soul_lantern sweet_berry_bush warped_fungus warped_roots nether_sprouts crimson_fungus weeping_vines
		weeping_vines_plant twisting_vines twisting_vines_plant crimson_roots ice_crystal budding_amethyst
		amethyst_cluster sculk_vein icicle pointed_dripstone sulfur_spike cave_vines cave_vines_plant spore_blossom
		azalea flowering_azalea moss_carpet pink_petals wildflowers leaf_litter moss_block big_dripleaf
		big_dripleaf_stem small_dripleaf hanging_roots frogspawn decorated_pot pale_moss_block pale_moss_carpet
		pale_hanging_moss open_eyeblossom closed_eyeblossom firefly_bush`) {
		popped[n] = true
	}
}

var poppedEnds = []string{"_sapling", "mangrove_propagule", "_leaves", "_bed", "_door", "_button", "_pressure_plate",
	"_head", "_skull", "_candle", "candle", "_candle_cake", "shulker_box", "copper_lantern", "_banner", "coral",
	"coral_fan", "coral_wall_fan", "copper_golem_statue"}

func reaction(name string) pushReaction {
	switch name {
	case "piston_head", "moving_piston", "obsidian", "nether_portal", "end_portal", "anvil", "chipped_anvil",
		"damaged_anvil", "barrier", "end_gateway", "grindstone", "crying_obsidian", "respawn_anchor", "lodestone",
		"reinforced_deepslate":
		return reactBlock
	}
	switch {
	case strings.HasSuffix(name, "glazed_terracotta"):
		return reactPushOnly
	case strings.HasPrefix(name, "potted_"):
		return reactPopped
	case popped[name] || slices.ContainsFunc(poppedEnds, func(e string) bool { return strings.HasSuffix(name, e) }):
		return reactPopped
	}
	return reactNormal
}

// hasData reports blocks with a block entity, which pistons never move.
func hasData(name string) bool {
	switch name {
	case "chest", "trapped_chest", "ender_chest", "furnace", "blast_furnace", "smoker", "barrel", "hopper",
		"dispenser", "dropper", "crafter", "beacon", "spawner", "trial_spawner", "vault", "brewing_stand",
		"enchanting_table", "jukebox", "lectern", "daylight_detector", "moving_piston", "comparator", "command_block",
		"chain_command_block", "repeating_command_block", "structure_block", "jigsaw", "end_gateway", "end_portal",
		"conduit", "campfire", "soul_campfire", "beehive", "bee_nest", "sculk_sensor", "calibrated_sculk_sensor",
		"sculk_catalyst", "sculk_shrieker", "chiseled_bookshelf", "creaking_heart", "test_block",
		"test_instance_block", "potent_sulfur":
		return true
	}
	return strings.HasSuffix(name, "_sign") || strings.HasSuffix(name, "_shelf") || strings.HasSuffix(name, "copper_chest")
}

// pushable reports a block a push towards d can act on; from is the side the
// push reaches it by.
func pushable(s uint16, p protocol.BlockPos, d direction, destroyable bool, from direction) bool {
	if p.Y < 0 || p.Y >= world.Height {
		return false
	}
	if s == 0 {
		return true
	}
	if d == down && p.Y == 0 || d == up && p.Y == world.Height-1 {
		return false
	}
	name := mcdata.BlockName(s)
	if name == "piston" || name == "sticky_piston" {
		return !is(s, "extended")
	}
	if mcdata.Hardness(s) < 0 {
		return false
	}
	switch reaction(name) {
	case reactBlock:
		return false
	case reactPopped:
		return destroyable
	case reactPushOnly:
		return d == from
	}
	return !hasData(name)
}

type push struct {
	w             *World
	piston        protocol.BlockPos
	d, face       direction
	move, destroy []protocol.BlockPos
}

func isSticky(name string) bool { return name == "slime_block" || name == "honey_block" }

func (w *World) sticks(a, b protocol.BlockPos) bool {
	n, m := mcdata.BlockName(w.Block(a)), mcdata.BlockName(w.Block(b))
	if n == "honey_block" && m == "slime_block" || n == "slime_block" && m == "honey_block" {
		return false
	}
	return isSticky(n) || isSticky(m)
}

// resolvePush lists what the piston at p would move and break.
func (w *World) resolvePush(p protocol.BlockPos, face direction, extending bool) (*push, bool) {
	r := &push{w: w, piston: p, face: face, d: face}
	start := face.from(p)
	if !extending {
		r.d = face.opposite()
		start = face.from(start)
	}
	s := w.Block(start)
	if !pushable(s, start, r.d, false, face) {
		if extending && reaction(mcdata.BlockName(s)) == reactPopped {
			r.destroy = append(r.destroy, start)
			return r, true
		}
		return r, false
	}
	if !r.line(start, r.d) {
		return r, false
	}
	for i := 0; i < len(r.move); i++ {
		if isSticky(mcdata.BlockName(w.Block(r.move[i]))) && !r.branches(r.move[i]) {
			return r, false
		}
	}
	return r, true
}

func (r *push) line(start protocol.BlockPos, from direction) bool {
	w := r.w
	s := w.Block(start)
	if s == 0 || !pushable(s, start, r.d, false, from) || start == r.piston || slices.Contains(r.move, start) {
		return true
	}
	back := r.d.opposite()
	at := func(p protocol.BlockPos, d direction, n int) protocol.BlockPos {
		return p.Add(d.x*int32(n), d.y*int32(n), d.z*int32(n))
	}
	count := 1
	if count+len(r.move) > maxPush {
		return false
	}
	for prev := start; isSticky(mcdata.BlockName(w.Block(prev))); {
		q := at(start, back, count)
		b := w.Block(q)
		if b == 0 || !w.sticks(prev, q) || !pushable(b, q, r.d, false, back) || q == r.piston {
			break
		}
		if count++; count+len(r.move) > maxPush {
			return false
		}
		prev = q
	}
	added := 0
	for i := count - 1; i >= 0; i-- {
		r.move = append(r.move, at(start, back, i))
		added++
	}
	for i := 1; ; i++ {
		q := at(start, r.d, i)
		if hit := slices.Index(r.move, q); hit >= 0 {
			// The line ran into one already listed: it goes first.
			n := len(r.move) - added
			r.move = slices.Concat(r.move[:hit], r.move[n:], r.move[hit:n])
			for j := 0; j <= hit+added; j++ {
				if isSticky(mcdata.BlockName(w.Block(r.move[j]))) && !r.branches(r.move[j]) {
					return false
				}
			}
			return true
		}
		b := w.Block(q)
		if b == 0 {
			return true
		}
		if !pushable(b, q, r.d, true, r.d) || q == r.piston {
			return false
		}
		if reaction(mcdata.BlockName(b)) == reactPopped {
			r.destroy = append(r.destroy, q)
			return true
		}
		if len(r.move) >= maxPush {
			return false
		}
		r.move = append(r.move, q)
		added++
	}
}

func (r *push) branches(p protocol.BlockPos) bool {
	for _, d := range directions {
		if d.sameAxis(r.d) {
			continue
		}
		if q := d.from(p); r.w.sticks(q, p) && !r.line(q, d) {
			return false
		}
	}
	return true
}

// moveBlocks turns what moves into moving pistons, which land two ticks later.
func (w *World) moveBlocks(p protocol.BlockPos, face direction, extending, sticky bool) bool {
	arm := face.from(p)
	if !extending && mcdata.BlockName(w.Block(arm)) == "piston_head" {
		w.setState(arm, 0, updateInvisible|updateKnownShape|updateSkipSideEffects)
	}
	r, ok := w.resolvePush(p, face, extending)
	if !ok {
		return false
	}
	states := make([]uint16, len(r.move))
	left := map[protocol.BlockPos]uint16{}
	for i, q := range r.move {
		states[i] = w.Block(q)
		left[q] = states[i]
	}
	broken := make([]uint16, len(r.destroy))
	for i := len(r.destroy) - 1; i >= 0; i-- {
		q := r.destroy[i]
		broken[i] = w.Block(q)
		w.dropBlock(q, broken[i])
		w.BreakEffect(q, broken[i], nil)
		w.setState(q, 0, updateClients|updateKnownShape)
	}
	var pushed []uint16
	for i := len(r.move) - 1; i >= 0; i-- {
		pushed = append(pushed, w.Block(r.move[i]))
		q := r.d.from(r.move[i])
		delete(left, q)
		m := mcdata.StateWith("moving_piston", "facing", face.name)
		w.setState(q, m, updateInvisible|updateByPiston|updateSkipSideEffects)
		w.startMoving(&movingPiston{pos: q, state: states[i], direction: face, extending: extending})
	}
	if extending {
		kind := "normal"
		if sticky {
			kind = "sticky"
		}
		head := mcdata.StateWith("piston_head", "facing", face.name, "type", kind)
		delete(left, arm)
		w.setState(arm, mcdata.StateWith("moving_piston", "facing", face.name, "type", kind),
			updateInvisible|updateByPiston|updateSkipSideEffects)
		w.startMoving(&movingPiston{pos: arm, state: head, direction: face, extending: true, source: true})
	}
	var vacated []protocol.BlockPos
	for _, q := range r.move {
		if _, ok := left[q]; ok {
			vacated = append(vacated, q)
		}
	}
	vacated = javaHashOrder(vacated)
	for _, q := range vacated {
		w.setState(q, 0, updateClients|updateKnownShape|updateByPiston)
	}
	for _, q := range vacated {
		w.updateIndirectShapes(q, left[q], updateClients)
		w.updateNeighbourShapes(q, 0, updateClients)
	}
	for i := len(r.destroy) - 1; i >= 0; i-- {
		q := r.destroy[i]
		name := mcdata.BlockName(broken[i])
		w.onRemove(q, broken[i], name, false)
		w.updateIndirectShapes(q, broken[i], updateClients)
		w.updateNeighborsAt(q, name)
	}
	for j, i := 0, len(r.move)-1; i >= 0; i, j = i-1, j+1 {
		w.updateNeighborsAt(r.move[i], mcdata.BlockName(pushed[j]))
	}
	if extending {
		w.updateNeighborsAt(arm, "piston_head")
	}
	return true
}

// movingPiston is the block entity of a block on its way.
type movingPiston struct {
	pos               protocol.BlockPos
	state             uint16 // the block moving
	direction         direction
	extending, source bool
	progress, last    float64
	ticked            int64
	done              bool
}

func (w *World) startMoving(m *movingPiston) {
	r := w.redstoneState()
	if old := r.moving[m.pos]; old != nil {
		old.done = true
	}
	r.moving[m.pos] = m
	r.movers = append(r.movers, m)
}

func (m *movingPiston) way() direction {
	if m.extending {
		return m.direction
	}
	return m.direction.opposite()
}

func (w *World) dropMoving(m *movingPiston) {
	m.done = true
	if r := w.redstoneState(); r.moving[m.pos] == m {
		delete(r.moving, m.pos)
	}
}

// finishMoving lands a block at once, as when its piston turns around.
func (w *World) finishMoving(m *movingPiston) {
	if m.done || m.last >= 1 {
		return
	}
	m.progress, m.last = 1, 1
	w.dropMoving(m)
	if mcdata.BlockName(w.Block(m.pos)) != "moving_piston" {
		return
	}
	var s uint16
	if !m.source {
		s = w.fitState(m.pos, m.state)
	}
	w.setState(m.pos, s, updateAll)
	w.neighborChangedAt(m.pos, mcdata.BlockName(s))
}

// fitState is a landing block after seeing all its neighbours.
func (w *World) fitState(p protocol.BlockPos, s uint16) uint16 {
	for _, d := range shapeOrder {
		if s == 0 {
			break
		}
		n := d.from(p)
		s = w.updateShape(p, s, d, n, w.Block(n))
	}
	return s
}

func (w *World) tickMoving() {
	r := w.redstoneState()
	for i := 0; i < len(r.movers); i++ {
		m := r.movers[i]
		if m.done {
			continue
		}
		m.ticked = w.Age()
		m.last = m.progress
		if m.last < 1 {
			next := min(1, m.progress+.5)
			w.carryByPiston(m, next)
			m.progress = next
			continue
		}
		w.dropMoving(m)
		if mcdata.BlockName(w.Block(m.pos)) != "moving_piston" {
			continue
		}
		s := w.fitState(m.pos, m.state)
		if s == 0 {
			w.setState(m.pos, m.state, updateInvisible|updateKnownShape|updateByPiston|updateSkipSideEffects)
			w.destroy(m.pos, updateAll)
			continue
		}
		if mcdata.Property(s, "waterlogged") == "true" {
			s = with(s, "waterlogged", false)
		}
		w.setState(m.pos, s, updateAll|updateByPiston)
		w.neighborChangedAt(m.pos, mcdata.BlockName(s))
	}
	r.movers = slices.DeleteFunc(r.movers, func(m *movingPiston) bool { return m.done })
}

// carryByPiston pushes the entities in the way of a moving block, and takes
// along the ones on top of honey.
func (w *World) carryByPiston(m *movingPiston, next float64) {
	way := m.way()
	step := next - m.progress
	offset := m.progress - 1
	if !m.extending {
		offset = 1 - m.progress
	}
	at := protocol.Vec3{X: float64(m.pos.X) + float64(m.direction.x)*offset,
		Y: float64(m.pos.Y) + float64(m.direction.y)*offset, Z: float64(m.pos.Z) + float64(m.direction.z)*offset}
	name := mcdata.BlockName(m.state)
	honey := name == "honey_block" && way.y == 0
	v := protocol.Vec3{X: float64(way.x), Y: float64(way.y), Z: float64(way.z)}
	var boxes []world.AABB
	for _, b := range mcdata.Collision(m.state) {
		box := world.AABB{Min: at.Add(protocol.Vec3{X: b.MinX, Y: b.MinY, Z: b.MinZ}),
			Max: at.Add(protocol.Vec3{X: b.MaxX, Y: b.MaxY, Z: b.MaxZ})}
		// The space swept in this step.
		box.Min = box.Min.Add(protocol.Vec3{X: math.Min(0, v.X*step), Y: math.Min(0, v.Y*step), Z: math.Min(0, v.Z*step)})
		box.Max = box.Max.Add(protocol.Vec3{X: math.Max(0, v.X*step), Y: math.Max(0, v.Y*step), Z: math.Max(0, v.Z*step)})
		boxes = append(boxes, box)
	}
	for _, e := range w.Entities() {
		if e.dead || e.player != nil && e.player.GameMode() == protocol.Spectator || e.meta.StandFlags&protocol.StandMarker != 0 {
			continue
		}
		box := e.Box()
		hit := slices.ContainsFunc(boxes, box.Intersects)
		riding := honey && e.onGround && slices.ContainsFunc(boxes, func(b world.AABB) bool {
			b.Min.Y, b.Max.Y = b.Max.Y-.1, b.Max.Y+.5
			return box.Intersects(b)
		})
		if !hit && !riding {
			continue
		}
		loc := e.loc
		loc.Vec3 = loc.Add(protocol.Vec3{X: v.X * (step + .01), Y: v.Y * (step + .01), Z: v.Z * (step + .01)})
		if e.player != nil {
			e.player.Teleport(w, loc)
		} else {
			e.SetPosition(loc)
		}
		if name == "slime_block" {
			e.SetVelocity(v)
		}
	}
}
