package server

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"sync/atomic"
	"time"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// World is a world actor. Except for Name, Server and Post, its methods must
// run on its goroutine.
type World struct {
	Blocks *world.World // owned by the world goroutine
	Value  any          // free for the game layer
	// TrackRange limits how far (horizontally, in blocks) entities are sent;
	// 0 means as far as chunks are loaded. Useful in crowded lobbies.
	TrackRange float64
	// Manual turns the server's replication off: whoever runs the world (e.g. a
	// match guilan, from Hooks.Packet and Hooks.Tick) sends chunks, entities,
	// movement and respawns itself. The server keeps keep-alive, ping, chat and
	// commands. Set it before the first player arrives.
	Manual bool
	// LocatorBar shows the other players in the locator bar (1.21.6+), off by
	// default. It reaches past TrackRange. Set it on the world goroutine or
	// before the first player arrives.
	LocatorBar bool
	// Advancements turns advancements on in this world; Options.Advancements
	// turns them on in all. Off by default: the screen is empty and none are
	// earned. Set it before the first player arrives.
	Advancements bool
	// Hunger turns hunger on in this world; Options.Hunger turns it on in all.
	// Off by default. Set it on the world goroutine or before the first player
	// arrives.
	Hunger bool
	// Redstone turns redstone on in this world; Options.Redstone turns it on
	// in all. Off by default. Set it on the world goroutine or before the
	// first player arrives.
	Redstone bool
	// Rules are the world's own limits; set them on the world goroutine or
	// before the first player arrives.
	Rules Rules

	name    string
	dayTime int64
	weather weather
	// fullBright is Rules.FullBright as the players have it.
	fullBright bool
	s          *Server
	actor      *actor
	timers     timers
	red        *redstone // nil until redstone runs
	players    map[int32]*Player
	entities   map[int32]*Entity
	moves      []move
	closing    bool

	stats     atomic.Pointer[WorldInfo]
	statSince time.Time
	statTicks int
	statBusy  time.Duration
}

type move struct {
	p   *Player
	to  *World
	loc protocol.Location
}

// Name is the unique world identifier ("guilan:spawn").
func (w *World) Name() string { return w.name }

// Server owning the world.
func (w *World) Server() *Server { return w.s }

// Post runs fn on the world goroutine; false if the world is gone.
func (w *World) Post(fn func()) bool { return w.actor.post(fn) }

// After runs fn after ticks.
func (w *World) After(ticks int, fn func()) (cancel func()) { return w.timers.add(ticks, 0, fn) }

// Every runs fn each ticks.
func (w *World) Every(ticks int, fn func()) (cancel func()) { return w.timers.add(ticks, ticks, fn) }

// Age is the number of ticks the world has run.
func (w *World) Age() int64 { return w.timers.now }

// Players in the world, ordered by entity ID.
func (w *World) Players() []*Player {
	return slices.SortedFunc(maps.Values(w.players), func(a, b *Player) int { return cmp.Compare(a.eid(), b.eid()) })
}

// Entities including players, ordered by ID.
func (w *World) Entities() []*Entity {
	return slices.SortedFunc(maps.Values(w.entities), func(a, b *Entity) int { return cmp.Compare(a.id, b.id) })
}

// Entity by ID, or nil.
func (w *World) Entity(id int32) *Entity { return w.entities[id] }

// Spawn adds a non-player entity; viewers see it at the end of the tick.
func (w *World) Spawn(e *Entity) *Entity {
	if e.world == nil && e.player == nil {
		e.id = w.s.eid.Add(1)
		e.world, e.sent = w, e.loc
		e.dead, e.age, e.stuck = false, 0, false
		if e.health <= 0 {
			e.health, e.meta.Health = e.maxHealth, e.maxHealth
		}
		w.entities[e.id] = e
	}
	return e
}

func (w *World) despawn(e *Entity) {
	if e.world != w {
		return
	}
	e.unmount()
	delete(w.entities, e.id)
	for _, p := range w.players {
		p.unsee(e)
	}
	e.world, e.nav = nil, navigation{}
	if e.OnRemove != nil {
		w.actor.guard(func() { e.OnRemove(e) }, w.panicked)
	}
}

// Broadcast sends a packet to every player in the world.
func (w *World) Broadcast(pk protocol.Packet) {
	for _, p := range w.players {
		p.Send(pk)
	}
}

// Message sends a system message to the world.
func (w *World) Message(t protocol.Text) { w.Broadcast(&protocol.Chat{Message: t, Position: 1}) }

// SendViewers sends a packet to the players who currently see e.
func (w *World) SendViewers(e *Entity, pk protocol.Packet) {
	for _, p := range w.players {
		if _, ok := p.viewing[e.id]; ok {
			p.Send(pk)
		}
	}
}

// Sound plays a sound at a position to the whole world.
func (w *World) Sound(name string, at protocol.Vec3, volume, pitch float32) {
	w.Broadcast(&protocol.Sound{Name: name, Category: protocol.SoundPlayers, Pos: at, Volume: volume, Pitch: pitch})
}

// SetBlock changes a block; players are told at the end of the tick.
// With redstone on, the change acts on its neighbours as in the vanilla game;
// Blocks.SetBlock only has them look again on the next tick.
func (w *World) SetBlock(p protocol.BlockPos, state uint16) bool {
	if !w.redstoneOn() {
		return w.Blocks.SetBlock(p, state)
	}
	if state != 0 {
		if shaped := w.shapeFromNeighbours(p, state); shaped != 0 {
			state = shaped
		}
	}
	old := w.Block(p)
	if !w.setState(p, state, updateAll) {
		return false
	}
	// Levers and buttons set by code act as if used.
	for _, s := range [2]uint16{old, state} {
		if name := mcdata.BlockName(s); name == "lever" || isButton(name) {
			w.updateConnected(p, s, name)
		}
	}
	return true
}

// Block state at p.
func (w *World) Block(p protocol.BlockPos) uint16 { return w.Blocks.Block(p) }

// EntityHit returns the closest entity (except skip) the ray crosses before
// maxDist or a solid block.
func (w *World) EntityHit(from, dir protocol.Vec3, maxDist float64, skip *Entity) (*Entity, float64) {
	dir = dir.Normalize()
	if h, ok := w.Blocks.Raycast(from, dir, maxDist); ok {
		maxDist = h.Distance
	}
	var best *Entity
	for _, e := range w.Entities() {
		if e == skip || e.dead || e.meta.StandFlags&protocol.StandMarker != 0 {
			continue
		}
		if d, ok := e.Box().Ray(from, dir); ok && d <= maxDist {
			best, maxDist = e, d
		}
	}
	return best, maxDist
}

// BreakEffect shows the particles and sound of a broken block.
func (w *World) BreakEffect(pos protocol.BlockPos, state uint16, except *Player) {
	if mcdata.BlockID(state) == 0 {
		return
	}
	for _, p := range w.players {
		if p != except {
			p.Send(&protocol.WorldEvent{Event: 2001, Pos: pos, Data: int32(state)})
		}
	}
}

func (w *World) start() {
	w.statSince = time.Now()
	w.actor.start(w.tick, w.flushMoves, w.panicked)
}

func (w *World) panicked(r any) {
	tell2(&w.s.Hooks.WorldPanic, w, r, func(f func()) { w.actor.guard(f, nil) })
}

// Commands handled per player and tick: isolated players get few and come
// after everyone else.
const (
	commandsPerTick = 32
	isolatedPerTick = 4
)

func (w *World) tick() {
	start := time.Now()
	players := w.Players()
	slices.SortStableFunc(players, func(a, b *Player) int {
		return cmp.Compare(boolInt(a.isolated.Load()), boolInt(b.isolated.Load()))
	})
	for _, p := range players {
		if p.World() == w {
			p.tick()
		}
		w.flushMoves()
	}
	w.tickTime()
	w.tickWeather()
	w.timers.tick(w.actor, w.panicked)
	w.flushMoves()
	for _, e := range w.Entities() {
		if e.player == nil && e.world == w {
			w.actor.guard(func() { w.step(e) }, w.panicked)
		}
		if e.Tick != nil && e.world == w && !e.dead {
			w.actor.guard(func() { e.Tick(e) }, w.panicked)
		}
	}
	tell(&w.s.Hooks.Tick, w, func(f func()) { w.actor.guard(f, w.panicked) })
	w.flushMoves()
	w.actor.guard(w.tickRedstone, w.panicked)
	w.flushMoves()
	w.carry()
	if !w.Manual {
		w.sync()
	}

	w.statTicks++
	w.statBusy += time.Since(start)
	if d := time.Since(w.statSince); d >= 500*time.Millisecond {
		w.stats.Store(&WorldInfo{Name: w.name, Players: len(w.players), Entities: len(w.entities),
			TPS: min(TickRate, float64(w.statTicks)/d.Seconds()), TickTime: w.statBusy / time.Duration(w.statTicks)})
		w.statSince, w.statTicks, w.statBusy = time.Now(), 0, 0
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// flushMoves performs the world changes requested by Teleport. Doing it
// between handlers means a handler never loses ownership halfway.
func (w *World) flushMoves() {
	for len(w.moves) > 0 {
		m := w.moves[0]
		w.moves = w.moves[1:]
		if m.p.World() != w {
			continue
		}
		if m.p.closed.Load() {
			w.quit(m.p) // this world may be about to stop
			continue
		}
		w.remove(m.p)
		m.p.enter(m.to, m.loc, false)
	}
}

// remove takes a player out of the world (it stays online).
func (w *World) remove(p *Player) {
	tell2(&w.s.Hooks.LeaveWorld, p, w, func(f func()) { w.actor.guard(f, w.panicked) })
	p.unmount()
	p.visit++
	p.fakes = nil
	for _, o := range w.players {
		if o != p {
			o.unsee(p.Entity)
		}
	}
	clear(p.viewing)
	w.forgetWaypoints(p)
	delete(w.players, p.eid())
	delete(w.entities, p.eid())
}

// quit is the single cleanup path of a disconnected player.
func (w *World) quit(p *Player) {
	if _, here := w.players[p.eid()]; !here {
		return
	}
	w.remove(p)
	p.setOwner(nil)
	w.s.coord.post(func() { w.s.quit(p) })
}

func (w *World) visible(v *Player, e *Entity) bool {
	if e.player == v || e.hidden[v.eid()] {
		return false
	}
	if e.VisibleTo != nil && !e.VisibleTo(v) {
		return false
	}
	if e.player != nil && e.player.restricted {
		return false
	}
	if !v.hasChunk(world.Of(e.loc.Block())) {
		return false
	}
	if r := w.TrackRange; r > 0 && (math.Abs(e.loc.X-v.loc.X) > r || math.Abs(e.loc.Z-v.loc.Z) > r) {
		return false
	}
	if !w.s.Hooks.CanSee.Run(func(h func(*Player, *Entity) bool) bool { return h(v, e) }) {
		return false
	}
	return true
}

// sync sends the visible effects of the tick.
func (w *World) sync() {
	w.flushBlocks()
	w.flushLight()
	players := w.Players()
	entities := w.Entities()
	for _, e := range entities {
		w.syncEntity(e)
	}
	type mounted struct {
		viewer  *Player
		vehicle *Entity
	}
	var spawned []mounted
	for _, v := range players {
		for _, e := range entities {
			_, seen := v.viewing[e.id]
			switch want := w.visible(v, e); {
			case want && !seen:
				v.see(e)
				if len(e.riders) > 0 {
					spawned = append(spawned, mounted{v, e})
				}
				if e.vehicle != nil {
					spawned = append(spawned, mounted{v, e.vehicle})
				}
			case !want && seen:
				v.unsee(e)
			}
		}
	}
	w.syncWaypoints(players)
	// After every spawn, as a mount needs both entities on the client.
	for _, m := range spawned {
		if m.viewer.Sees(m.vehicle) || m.vehicle.player == m.viewer {
			m.viewer.Send(&protocol.SetPassengers{EntityID: m.vehicle.id, Passengers: m.vehicle.passengerIDs()})
		}
	}
}

func (w *World) syncEntity(e *Entity) {
	if p := e.player; p != nil {
		e.equip = p.inv.shownEquipment()
	}
	to, from := e.loc, e.sent
	hasPos := to.Vec3 != from.Vec3 && e.vehicle == nil // clients seat passengers
	hasRot := to.Yaw != from.Yaw || to.Pitch != from.Pitch
	if hasPos || hasRot {
		if d := to.Sub(from.Vec3); math.Abs(d.X) > 7.9 || math.Abs(d.Y) > 7.9 || math.Abs(d.Z) > 7.9 {
			w.sendTeleport(e, to, e.onGround)
		} else {
			w.SendViewers(e, &protocol.EntityMove{EntityID: e.id, From: from.Vec3, To: to.Vec3, Yaw: to.Yaw, Pitch: to.Pitch,
				HasPos: hasPos, HasRot: hasRot, OnGround: e.onGround})
		}
		if to.Yaw != from.Yaw {
			w.SendViewers(e, &protocol.EntityHeadLook{EntityID: e.id, Yaw: to.Yaw})
		}
		e.sent = to
	} else if e.vehicle != nil {
		e.sent = to
	}
	if eq := e.equipmentPacket(false); len(eq.Items) > 0 {
		w.SendViewers(e, eq)
		e.sentEquip = e.equip
	}
	if e.metaDirty {
		w.sendMetadata(e)
		if p := e.player; p != nil {
			p.Send(p.metadataOf(e))
		}
		e.metaDirty = false
	}
}

func (w *World) flushBlocks() {
	changed := w.Blocks.TakeChanges()
	if len(changed) == 0 {
		return
	}
	sections := map[protocol.BlockPos][]protocol.BlockChange{}
	for _, p := range changed {
		k := protocol.BlockPos{X: p.X >> 4, Y: p.Y >> 4, Z: p.Z >> 4}
		sections[k] = append(sections[k], protocol.BlockChange{Pos: p, State: w.Blocks.Block(p)})
	}
	for k, list := range sections {
		var pk protocol.Packet = &protocol.MultiBlockChange{Changes: list}
		if len(list) == 1 {
			pk = &list[0]
		}
		for _, p := range w.players {
			if p.hasChunk(world.ChunkPos{X: k.X, Z: k.Z}) {
				p.Send(pk)
			}
		}
	}
}
