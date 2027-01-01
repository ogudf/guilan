package server

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// Redstone follows the model of the vanilla game: a block change updates its
// neighbours in a fixed order (neighbour and shape updates), delayed work is a
// queue of scheduled ticks with priorities, and pistons and note blocks act
// through block events processed after them.

// Update flags of a block change, as in the vanilla game.
const (
	updateNeighbours = 1 << iota
	updateClients
	updateInvisible
	_
	updateKnownShape // no shape updates
	_
	updateByPiston
	updateSkipShapeOnWire
	updateSkipSideEffects
	updateSkipOnPlace

	updateAll = updateNeighbours | updateClients
)

const (
	maxChain    = 1_000_000 // neighbour updates of one cause
	maxTicksRun = 65536     // scheduled ticks per tick
)

// Priorities of scheduled ticks, lowest first.
const (
	priorityExtremelyHigh = -3
	priorityVeryHigh      = -2
	priorityHigh          = -1
	priorityNormal        = 0
)

type tickKey struct {
	pos  protocol.BlockPos
	name string
}

type scheduledTick struct {
	tickKey
	at       int64
	priority int
	order    int64
}

type blockEvent struct {
	pos   protocol.BlockPos
	name  string
	a, b  int
	epoch int64
}

type redstone struct {
	scheduled map[tickKey]bool
	later     []scheduledTick
	running   map[tickKey]bool
	order     int64

	events []blockEvent
	queued map[blockEvent]bool

	stack, added []neighbourUpdate
	chain        int

	// silent stops wires from emitting while a wire reads its own power.
	silent bool

	outputs   map[protocol.BlockPos]int // of comparators, their block entity
	moving    map[protocol.BlockPos]*movingPiston
	movers    []*movingPiston // in the order they started
	detectors map[protocol.BlockPos]bool
	viewers   map[protocol.BlockPos]int // of trapped chests
	toggles   []torchToggle
	sculk     map[protocol.BlockPos]int // last vibration frequency
	// sensors are the sculk sensors of the chunks already searched for them.
	sensors  map[protocol.BlockPos]bool
	searched map[world.ChunkPos]bool
}

type torchToggle struct {
	pos protocol.BlockPos
	at  int64
}

func (w *World) redstoneOn() bool { return !w.Manual && (w.Redstone || w.s.opt.Redstone) }

func (w *World) redstoneState() *redstone {
	if w.red == nil {
		w.red = &redstone{scheduled: map[tickKey]bool{}, running: map[tickKey]bool{}, queued: map[blockEvent]bool{},
			outputs: map[protocol.BlockPos]int{}, moving: map[protocol.BlockPos]*movingPiston{},
			detectors: map[protocol.BlockPos]bool{}, viewers: map[protocol.BlockPos]int{},
			sculk: map[protocol.BlockPos]int{}, sensors: map[protocol.BlockPos]bool{},
			searched: map[world.ChunkPos]bool{}}
	}
	return w.red
}

// UpdateRedstone makes the blocks around pos look at their power again, for
// changes that are not of a block (what a comparator reads, say). World
// goroutine.
func (w *World) UpdateRedstone(pos protocol.BlockPos) {
	if !w.redstoneOn() {
		return
	}
	w.redstoneState()
	s := w.Block(pos)
	name := mcdata.BlockName(s)
	w.updateNeighborsAt(pos, name)
	w.updateOutputSignal(pos, name)
	if s != 0 {
		w.neighborChangedAt(pos, name)
	}
}

// schedule runs the tick of the block at p after delay ticks, unless one is
// already waiting.
func (w *World) schedule(p protocol.BlockPos, name string, delay, priority int) {
	r := w.redstoneState()
	k := tickKey{p, name}
	if r.scheduled[k] {
		return
	}
	r.scheduled[k] = true
	r.order++
	r.later = append(r.later, scheduledTick{k, w.Age() + int64(delay), priority, r.order})
}

func (w *World) hasTick(p protocol.BlockPos, name string) bool {
	return w.redstoneState().scheduled[tickKey{p, name}]
}

func (w *World) willTick(p protocol.BlockPos, name string) bool {
	return w.redstoneState().running[tickKey{p, name}]
}

func (w *World) blockEvent(p protocol.BlockPos, name string, a, b int) {
	r := w.redstoneState()
	e := blockEvent{pos: p, name: name, a: a, b: b}
	if !r.queued[e] {
		r.queued[e] = true
		r.events = append(r.events, e)
	}
}

// tickRedstone runs the parts of a tick in the order of the vanilla game:
// scheduled ticks, block events, entities and block entities.
func (w *World) tickRedstone() {
	if !w.redstoneOn() {
		return
	}
	r := w.redstoneState()
	w.absorb()
	w.runScheduled()
	for i := 0; i < len(r.events) && i < maxTicksRun; i++ {
		e := r.events[i]
		delete(r.queued, e)
		if s := w.Block(e.pos); mcdata.BlockName(s) == e.name {
			w.triggerEvent(e.pos, s, e.name, e.a, e.b)
		}
		r.events[i] = blockEvent{}
	}
	r.events = slices.DeleteFunc(r.events, func(e blockEvent) bool { return e.name == "" })
	w.touchEntities()
	w.tickMoving()
	if w.Age()%TickRate == 0 {
		w.tickDetectors()
	}
}

func (w *World) runScheduled() {
	r := w.red
	var due []scheduledTick
	age := w.Age()
	rest := r.later[:0]
	for _, t := range r.later {
		if t.at <= age {
			due = append(due, t)
		} else {
			rest = append(rest, t)
		}
	}
	r.later = rest
	slices.SortFunc(due, func(a, b scheduledTick) int {
		return cmp.Or(cmp.Compare(a.at, b.at), cmp.Compare(a.priority, b.priority), cmp.Compare(a.order, b.order))
	})
	if len(due) > maxTicksRun {
		r.later = append(r.later, due[maxTicksRun:]...)
		due = due[:maxTicksRun]
	}
	for _, t := range due {
		delete(r.scheduled, t.tickKey)
		r.running[t.tickKey] = true
	}
	for _, t := range due {
		delete(r.running, t.tickKey)
		if s := w.Block(t.pos); mcdata.BlockName(s) == t.name {
			w.tickBlock(t.pos, s, t.name)
		}
	}
}

// absorb updates around the blocks changed behind the back of SetBlock (the
// building tools, say).
func (w *World) absorb() {
	for _, p := range w.Blocks.TakeUpdates() {
		s := w.Block(p)
		name := mcdata.BlockName(s)
		if s != 0 {
			w.onPlace(p, s, name, 0, false)
			w.neighborChangedAt(p, name)
		}
		w.updateNeighborsAt(p, name)
		w.updateNeighbourShapes(p, w.Block(p), updateClients)
		w.updateOutputSignal(p, name)
	}
}

// setState is the block change of the vanilla game.
func (w *World) setState(p protocol.BlockPos, state uint16, flags int) bool {
	r := w.redstoneState()
	old := w.Block(p)
	if old == state || !w.Blocks.SetSimulated(p, state) {
		return false
	}
	oldName, name := mcdata.BlockName(old), mcdata.BlockName(state)
	moved := flags&updateByPiston != 0
	if oldName != name {
		delete(r.outputs, p)
		delete(r.viewers, p)
		delete(r.sculk, p)
		delete(r.detectors, p)
		if oldName == "moving_piston" && flags&updateSkipSideEffects == 0 {
			if m := r.moving[p]; m != nil {
				w.finishMoving(m)
			}
		}
		if oldName == "moving_piston" {
			delete(r.moving, p)
		}
	}
	if (oldName != name || isRail(name)) && (flags&updateNeighbours != 0 || moved) {
		w.onRemove(p, old, oldName, moved)
	}
	if w.Block(p) == state && flags&updateSkipOnPlace == 0 {
		w.onPlace(p, state, name, old, moved)
	}
	if w.Block(p) != state {
		return true
	}
	if flags&updateNeighbours != 0 {
		w.updateNeighborsAt(p, oldName)
		if analog(name) {
			w.updateOutputSignal(p, name)
		}
	}
	if flags&updateKnownShape == 0 {
		next := flags &^ (updateNeighbours | 32)
		w.updateIndirectShapes(p, old, next)
		w.updateNeighbourShapes(p, state, next)
		w.updateIndirectShapes(p, state, next)
	}
	return true
}

// change sets a block because of a signal, if the hooks let it.
func (w *World) change(p protocol.BlockPos, state uint16, flags int) bool {
	old := w.Block(p)
	if old == state {
		return false
	}
	ev := &RedstoneEvent{World: w, Pos: p, Old: old, New: state}
	if ask(&w.s.Hooks.Redstone, ev); ev.Cancelled {
		return false
	}
	return w.setState(p, ev.New, flags)
}

// destroy breaks a block the circuit has no room or support for.
func (w *World) destroy(p protocol.BlockPos, flags int) {
	s := w.Block(p)
	if s == 0 {
		return
	}
	w.BreakEffect(p, s, nil)
	w.dropBlock(p, s)
	w.setState(p, 0, flags)
}

func (w *World) dropBlock(p protocol.BlockPos, s uint16) {
	switch mcdata.BlockName(s) {
	case "water", "lava", "fire", "soul_fire", "piston_head", "moving_piston", "air":
		return
	}
	w.s.Hooks.BlockDrop.Run(func(h func(*World, protocol.BlockPos, uint16) bool) bool { return h(w, p, s) })
}

// A neighbourUpdate is one step of the updates of a change; it reports whether
// it has more to do.
type neighbourUpdate func() bool

// run keeps the order of the vanilla game: what an update causes runs before
// what was left of its siblings.
func (w *World) run(u neighbourUpdate) {
	r := w.redstoneState()
	running := r.chain > 0
	tooMany := r.chain >= maxChain
	r.chain++
	if !tooMany {
		if running {
			r.added = append(r.added, u)
		} else {
			r.stack = append(r.stack, u)
		}
	}
	if running {
		return
	}
	defer func() { r.stack, r.added, r.chain = r.stack[:0], r.added[:0], 0 }()
	for len(r.stack) > 0 || len(r.added) > 0 {
		for i := len(r.added) - 1; i >= 0; i-- {
			r.stack = append(r.stack, r.added[i])
		}
		r.added = r.added[:0]
		top := len(r.stack) - 1
		next := r.stack[top]
		for len(r.added) == 0 {
			if !next() {
				r.stack = r.stack[:top]
				break
			}
		}
	}
}

// updateNeighborsAt tells the six neighbours of p that a block of source
// changed there.
func (w *World) updateNeighborsAt(p protocol.BlockPos, source string) {
	w.updateNeighborsExcept(p, source, nil)
}

func (w *World) updateNeighborsExcept(p protocol.BlockPos, source string, skip *direction) {
	i := 0
	skipped := func() {
		if skip != nil && i < len(neighbourOrder) && neighbourOrder[i] == *skip {
			i++
		}
	}
	skipped()
	w.run(func() bool {
		n := neighbourOrder[i].from(p)
		i++
		w.neighborChanged(n, w.Block(n), source)
		skipped()
		return i < len(neighbourOrder)
	})
}

// neighborChangedAt tells the block at p alone.
func (w *World) neighborChangedAt(p protocol.BlockPos, source string) {
	w.run(func() bool {
		w.neighborChanged(p, w.Block(p), source)
		return false
	})
}

// updateNeighbourShapes has the neighbours of p fit the state now there.
func (w *World) updateNeighbourShapes(p protocol.BlockPos, state uint16, flags int) {
	for _, d := range shapeOrder {
		w.shapeUpdate(d.from(p), d.opposite(), p, state, flags)
	}
}

// shapeUpdate has the block at p fit its neighbour on side d, which is (or
// was) state.
func (w *World) shapeUpdate(p protocol.BlockPos, d direction, neighbour protocol.BlockPos, state uint16, flags int) {
	w.run(func() bool {
		s := w.Block(p)
		if s == 0 || flags&updateSkipShapeOnWire != 0 && mcdata.BlockName(s) == "redstone_wire" {
			return false
		}
		switch n := w.updateShape(p, s, d, neighbour, state); {
		case n == s:
		case n == 0:
			w.destroy(p, flags&^32)
		default:
			w.setState(p, n, flags&^32)
		}
		return false
	})
}

// updateOutputSignal tells the comparators that may be reading p.
func (w *World) updateOutputSignal(p protocol.BlockPos, source string) {
	for _, d := range horizontal {
		q := d.from(p)
		if conducts(w.Block(q)) && mcdata.BlockName(w.Block(q)) != "comparator" {
			q = d.from(q)
		}
		if mcdata.BlockName(w.Block(q)) == "comparator" {
			w.neighborChangedAt(q, source)
		}
	}
}

func onOff(b bool) string { return strconv.FormatBool(b) }

func prop(s uint16, name string) int {
	n, _ := strconv.Atoi(mcdata.Property(s, name))
	return n
}

func is(s uint16, name string) bool { return mcdata.Property(s, name) == "true" }

func with(s uint16, name string, v bool) uint16 { return mcdata.With(s, name, onOff(v)) }

func withInt(s uint16, name string, v int) uint16 { return mcdata.With(s, name, strconv.Itoa(v)) }
