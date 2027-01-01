package server

import (
	"slices"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

var playerType = mcdata.EntityID("player")

// arrive runs on w's goroutine and completes a join or transfer.
func (w *World) arrive(p *Player, loc protocol.Location, join bool) {
	if p.World() != w {
		return
	}
	if w.closing {
		def := w.s.DefaultWorld()
		p.enter(def, def.Blocks.Spawn, join)
		return
	}
	w.players[p.eid()] = p
	w.entities[p.eid()] = p.Entity
	p.Entity.world = w
	p.loc, p.sent, p.anchor = loc, loc, loc
	p.vel = protocol.Vec3{}
	p.using, p.meta.HandState = false, 0
	p.hunger.meal = meal{}
	if !w.Manual {
		p.switchHunger()
	}
	switch {
	case w.Manual:
		p.stale = true
		clear(p.chunks)
		p.pendingTeleport = 0
	case !join:
		// After a manual world the client's state is unknown: force a reload.
		if p.stale {
			p.stale = false
			p.Send(&protocol.Respawn{World: "guilan:refresh", GameMode: p.GameMode(), Previous: p.GameMode()})
		}
		p.Send(&protocol.Respawn{World: w.name, GameMode: p.GameMode(), Previous: p.GameMode()})
		p.sendState()
	default:
		p.sendState()
	}
	if !w.Manual {
		p.syncAdvancements()
	}
	if p.closed.Load() {
		w.quit(p)
		return
	}
	tell2(&w.s.Hooks.EnterWorld, p, w, func(f func()) { w.actor.guard(f, w.panicked) })
}

// sendState sends everything a client needs after join or respawn.
func (p *Player) sendState() {
	w := p.Entity.world
	clear(p.chunks)
	p.mining = 0 // a respawn resets the client's attributes
	p.center = world.Of(p.loc.Block())
	p.Send(&protocol.UpdateViewPosition{X: p.center.X, Z: p.center.Z})
	p.streamChunks()
	p.Send(&protocol.SpawnPosition{Pos: w.Blocks.Spawn.Block()})
	p.Send(w.timeUpdate())
	p.sendWeather()
	p.sendAbilities()
	if p.healthBoost != 0 {
		p.sendMaxHealth()
	}
	p.sendHealth()
	p.Send(&protocol.HeldItemChange{Slot: int8(p.inv.held)})
	p.SyncInventory()
	if p.xp > 0 { // games that draw the bar themselves never have any
		p.sendExperience()
	}
	for id, e := range p.effects {
		p.Send(&protocol.EntityEffect{EntityID: p.eid(), Effect: id, Amplifier: e.amplifier, Ticks: e.ticks, Flags: e.flags})
	}
	p.sendPosition(p.loc)
	p.Send(&protocol.EntityMetadata{EntityID: p.eid(), Kind: p.Kind, Meta: p.meta})
}

func (p *Player) sendPosition(l protocol.Location) {
	if p.virtual {
		return // no client to confirm
	}
	p.teleportID++
	p.pendingTeleport, p.teleportAge = p.teleportID, 0
	p.Send(&protocol.PlayerPosition{Loc: l, TeleportID: p.teleportID})
}

// Teleport moves the player, possibly to another world (w nil = current). A
// world change happens right after the running handler returns.
func (p *Player) Teleport(w *World, loc protocol.Location) {
	cur := p.Entity.world
	if cur == nil {
		return
	}
	p.detach()
	if w != nil && w != cur {
		cur.moves = append(slices.DeleteFunc(cur.moves, func(m move) bool { return m.p == p }), move{p, w, loc})
		return
	}
	p.loc, p.anchor = loc, loc
	p.updateChunks()
	p.sendPosition(loc)
	tell2(&p.s.Hooks.Teleport, p, loc, nil)
}

// Transfer is Teleport callable from any goroutine.
func (p *Player) Transfer(w *World, loc protocol.Location) {
	p.Do(func() { p.Teleport(w, loc) })
}

func (p *Player) hasChunk(c world.ChunkPos) bool { return p.chunks[c] }

func (p *Player) updateChunks() {
	c := world.Of(p.loc.Block())
	if c == p.center {
		return
	}
	p.center = c
	p.Send(&protocol.UpdateViewPosition{X: c.X, Z: c.Z})
	p.streamChunks()
}

// streamChunks loads the square around the center, nearest ring first.
func (p *Player) streamChunks() {
	r, c := int32(p.viewDist), p.center
	for k := range p.chunks {
		if max(k.X-c.X, c.X-k.X) > r || max(k.Z-c.Z, c.Z-k.Z) > r {
			delete(p.chunks, k)
			p.Send(&protocol.UnloadChunk{X: k.X, Z: k.Z})
		}
	}
	for d := int32(0); d <= r; d++ {
		for x := -d; x <= d; x++ {
			for z := -d; z <= d; z++ {
				if max(x, -x) != d && max(z, -z) != d {
					continue
				}
				k := world.ChunkPos{X: c.X + x, Z: c.Z + z}
				if !p.chunks[k] {
					p.chunks[k] = true
					if !p.virtual {
						p.Send(p.Entity.world.chunk(k))
						p.sendFakes(&k)
					}
				}
			}
		}
	}
}

// see spawns e on the player's client.
func (p *Player) see(e *Entity) {
	p.viewing[e.id] = e
	loc := e.sent
	switch {
	case e.mannequin != nil:
		p.showMannequin(e)
		return
	case p.asDisplay(e):
		p.Send(&protocol.SpawnEntity{EntityID: e.id, UUID: e.uuid, Type: textDisplayType, Loc: lifted(loc)})
		p.Send(p.metadataOf(e))
		return
	case e.player != nil:
		p.Send(&protocol.SpawnPlayer{EntityID: e.id, UUID: e.uuid, Loc: loc})
	case e.living():
		p.Send(&protocol.SpawnLiving{EntityID: e.id, UUID: e.uuid, Type: e.Type, Loc: loc, HeadYaw: loc.Yaw})
	default:
		p.Send(&protocol.SpawnEntity{EntityID: e.id, UUID: e.uuid, Type: e.Type, Loc: loc, Data: e.Data, Velocity: e.vel})
	}
	p.Send(p.metadataOf(e))
	if e.player != nil || e.living() {
		p.Send(&protocol.EntityHeadLook{EntityID: e.id, Yaw: loc.Yaw})
		if eq := e.equipmentPacket(true); len(eq.Items) > 0 {
			p.Send(eq)
		}
	}
}

func (p *Player) unsee(e *Entity) {
	if _, ok := p.viewing[e.id]; !ok {
		return
	}
	delete(p.viewing, e.id)
	p.Send(&protocol.DestroyEntities{IDs: []int32{e.id}})
}

// Sees reports whether e is spawned on this client.
func (p *Player) Sees(e *Entity) bool { _, ok := p.viewing[e.id]; return ok }

// SetSkin replaces the signed texture properties and refreshes every viewer
// and the player itself, keeping position and inventory. SkinChanged hooks
// update the tab entry.
func (p *Player) SetSkin(props []protocol.Property) {
	props = slices.Clone(props)
	p.props.Store(&props)
	w := p.Entity.world
	if w == nil {
		return
	}
	for _, v := range w.players {
		v.unsee(p.Entity) // respawned by the next sync
	}
	tell(&p.s.Hooks.SkinChanged, p, nil)
	for _, e := range p.viewing {
		p.unsee(e)
	}
	// Two respawns: the client only rebuilds itself when the world changes.
	p.Send(&protocol.Respawn{World: "guilan:refresh", GameMode: p.GameMode(), Previous: p.GameMode()})
	p.Send(&protocol.Respawn{World: w.name, GameMode: p.GameMode(), Previous: p.GameMode()})
	p.sendState()
}

// ---- state ----

// Health in half hearts (0-20).
func (p *Player) Health() float32 { return p.health }

// SetHealth updates the health bar. At 0 the client shows the death screen.
func (p *Player) SetHealth(h float32) {
	was := p.health
	p.health = max(0, min(p.maxHealth(), h))
	switch {
	case was <= 0 && p.health > 0: // back to life, as a vanilla respawn
		p.resetHunger()
		if _, ok := p.effects[mcdata.EffectID("absorption")]; !ok {
			p.setAbsorption(0)
		}
	case p.health <= 0:
		p.stopUsing()
		if was > 0 { // death ends every effect, as in vanilla
			p.deathEffects()
			p.ClearEffects()
		}
	}
	p.sendHealth()
	p.UpdateMeta(func(m *protocol.Metadata) { m.Health = p.health })
}

// SetFood sets the hunger bar (sprinting needs more than 6).
func (p *Player) SetFood(f int32) {
	p.food = max(0, min(maxFood, f))
	p.hunger.saturation = min(p.hunger.saturation, float32(p.food))
	p.SetHealth(p.health)
}

// SetGameMode changes mode and the matching abilities.
func (p *Player) SetGameMode(m protocol.GameMode) {
	p.gamemode.Store(int32(m))
	p.allowFly, p.flying = false, false
	p.Send(&protocol.GameState{Reason: protocol.GameChangeMode, Value: float32(m)})
	p.sendAbilities()
}

// SetFlight allows (and optionally starts) flying outside creative/spectator.
func (p *Player) SetFlight(allow, flying bool) {
	p.allowFly, p.flying = allow, allow && flying
	p.sendAbilities()
}

// CanFly reports whether flight is allowed.
func (p *Player) CanFly() bool {
	m := p.GameMode()
	return p.allowFly || m == protocol.Creative || m == protocol.Spectator
}

// Flying reports whether the player is currently flying.
func (p *Player) Flying() bool { return p.flying || p.GameMode() == protocol.Spectator }

func (p *Player) sendAbilities() {
	m := p.GameMode()
	p.Send(&protocol.Abilities{Invulnerable: m == protocol.Creative || m == protocol.Spectator,
		Flying: p.Flying(), AllowFlying: p.CanFly(), InstantBreak: m == protocol.Creative, FlySpeed: 0.05, WalkSpeed: 0.1})
}

// RemoveEffect ends an effect.
func (p *Player) RemoveEffect(name string) { p.removeEffect(mcdata.EffectID(name)) }

func (p *Player) removeEffect(id int8) {
	if _, ok := p.effects[id]; ok {
		e := p.effects[id]
		delete(p.effects, id)
		p.endEffect(mcdata.EffectName(id), e)
		p.Send(&protocol.RemoveEntityEffect{EntityID: p.eid(), Effect: id})
		p.clampHealth()
	}
}

// ClearEffects ends all effects.
func (p *Player) ClearEffects() {
	for id := range p.effects {
		p.removeEffect(id)
	}
}

// Effect returns the amplifier of an active effect.
func (p *Player) Effect(name string) (int8, bool) {
	if e := p.effects[mcdata.EffectID(name)]; e != nil {
		return e.amplifier, true
	}
	return 0, false
}

// Restricted reports the login-room state.
func (p *Player) Restricted() bool { return p.restricted }

// SetRestricted freezes and hides the player; only allowed commands work.
func (p *Player) SetRestricted(on bool, allowed ...string) {
	p.restrict(on, allowed)
	p.anchor = p.loc
}

func (p *Player) restrict(on bool, allowed []string) {
	p.restricted = on
	p.allowed = map[string]bool{}
	for _, a := range allowed {
		p.allowed[a] = true
	}
}

// Sneaking state.
func (p *Player) Sneaking() bool { return p.sneaking }

// Sprinting state.
func (p *Player) Sprinting() bool { return p.sprinting }

// UsingItem reports a held right click (bow, shield, food) and for how long.
func (p *Player) UsingItem() (bool, int) { return p.using, p.useTicks }

// HasMoved reports that the client sent movement after its first teleport.
func (p *Player) HasMoved() bool { return p.moved }

// SentSettings reports that the client sent its settings.
func (p *Player) SentSettings() bool { return p.settings }
