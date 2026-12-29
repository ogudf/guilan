package server

import (
	"math"
	"runtime/debug"
	"strings"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

const (
	keepAliveEvery   = 10 * TickRate
	keepAliveTimeout = 30 * TickRate
	maxReach         = 7.0 // sanity bound only; the anticheat is stricter
	commandCost      = 3   // penalty points per command
	viewCost         = 5   // and per change of view distance
)

// tick processes the player's input and timers.
func (p *Player) tick() {
	w := p.Entity.world
	if p.closed.Load() {
		w.quit(p)
		return
	}
	// A panic while handling one player's input only disconnects that player.
	defer func() {
		if r := recover(); r != nil {
			p.s.log.Error("panic handling player", "name", p.name, "panic", r, "stack", string(debug.Stack()))
			p.Kick(protocol.C("red", "Erro interno. Entre novamente."))
		}
	}()
	budget := commandsPerTick
	if p.isolated.Load() {
		budget = isolatedPerTick
	}
	// Stop as soon as a world change is pending: the rest is for the new owner.
	for n := min(len(p.inbox), budget); n > 0 && len(w.moves) == 0; n-- {
		p.handle(<-p.inbox)
	}
	// Manual worlds keep their own inventory and send their own attributes.
	if !w.Manual {
		p.syncMining()
	}
	p.ticks++
	p.kickIdle()
	if !p.virtual {
		if p.keepAliveAge > 0 {
			if p.keepAliveAge++; p.keepAliveAge > keepAliveTimeout {
				p.Kick(protocol.T("Tempo de conexão esgotado."))
			}
		} else if p.ticks%keepAliveEvery == 1 {
			p.keepAliveID, p.keepAliveAge = int64(p.ticks), 1
			p.Send(&protocol.KeepAlive{ID: p.keepAliveID})
		}
	}
	if p.pendingTeleport != 0 && !w.Manual {
		if p.teleportAge++; p.teleportAge >= 5*TickRate {
			p.sendPosition(p.loc)
		}
	}
	if p.using {
		p.useTicks++
	}
	p.tickRules()
	if p.ticks%10 == 0 {
		p.sendFakes(nil)
	}
	for id, e := range p.effects {
		if e.ticks > 0 {
			if e.ticks--; e.ticks == 0 {
				p.removeEffect(id)
			}
		}
	}
}

func (p *Player) handle(pk protocol.Packet) {
	p.noteActivity(pk)
	if v, ok := pk.(*protocol.ResourcePackStatus); ok {
		p.packStatus(v) // before the hooks: no game can skip it
	}
	for _, h := range p.s.Hooks.Packet {
		if !h(p, pk) {
			return
		}
	}
	if p.Entity.world.Manual {
		switch pk.(type) {
		case *protocol.KeepAliveResponse, *protocol.ChatMessage, *protocol.TabCompleteRequest:
		default:
			return
		}
	}
	switch v := pk.(type) {
	case *protocol.TeleportConfirm:
		if v.ID == p.pendingTeleport {
			p.pendingTeleport = 0
		}
	case *protocol.KeepAliveResponse:
		if p.keepAliveAge > 0 && v.ID == p.keepAliveID {
			ms := int32((p.keepAliveAge - 1) * 1000 / TickRate)
			if old := p.ping.Load(); old > 0 {
				ms = (old*3 + ms) / 4
			}
			p.ping.Store(ms)
			p.keepAliveAge = 0
		}
	case *protocol.PlayerMove:
		p.handleMove(v)
	case *protocol.ChatMessage:
		p.handleChat(v.Message)
	case *protocol.TabCompleteRequest:
		if !p.restricted {
			p.s.Commands.complete(p, v)
		}
	case *protocol.ClientSettings:
		p.settings = true
		p.UpdateMeta(func(m *protocol.Metadata) { m.SkinParts, m.LeftHanded = v.SkinParts, v.MainHand == 0 })
		if d := min(max(int(v.ViewDistance), 2), p.s.opt.ViewDistance); d != p.viewDist {
			p.viewDist = d
			p.Penalize(viewCost) // each change may resend hundreds of chunks
			p.streamChunks()
		}
	case *protocol.ClientAbilities:
		p.flying = v.Flying && p.CanFly()
		if v.Flying && !p.CanFly() {
			p.sendAbilities()
		}
	case *protocol.EntityAction:
		p.handleAction(v.Action)
	case *protocol.ArmSwing:
		if p.restricted || p.GameMode() == protocol.Spectator {
			return
		}
		p.swungAt = p.ticks
		anim := byte(0)
		if v.Hand == protocol.OffHand {
			anim = 3
		}
		p.Entity.world.SendViewers(p.Entity, &protocol.Animation{EntityID: p.eid(), Kind: anim})
		for _, h := range p.s.Hooks.Swing {
			h(p, v.Hand)
		}
	case *protocol.UseEntity:
		p.handleUseEntity(v)
	case *protocol.PlayerDig:
		p.handleDig(v)
	case *protocol.PlayerPlace:
		p.handlePlace(v)
	case *protocol.UseItem:
		p.handleUse(v.Hand)
	case *protocol.HeldSlot:
		if v.Slot >= 0 && v.Slot < 9 {
			if p.inv.held != int(v.Slot) {
				p.swungAt = p.ticks
			}
			p.inv.held = int(v.Slot)
			p.stopUsing()
			for _, h := range p.s.Hooks.HeldSlot {
				h(p, p.inv.held)
			}
		}
	case *protocol.ClickWindow:
		p.handleClick(v)
	case *protocol.ClosedWindow:
		for _, h := range p.s.Hooks.Closed {
			h(p, v.WindowID)
		}
		p.SyncInventory()
	case *protocol.CreativeSlot:
		if p.GameMode() == protocol.Creative && v.Slot >= 0 && int(v.Slot) < InventorySize {
			it := v.Item
			if it.Empty() || mcdata.ItemName(it.ID) == "" {
				it = protocol.ItemStack{}
			} else {
				it.Count = int8(min(int(it.Count), mcdata.MaxStack(it.ID)))
			}
			p.inv.slots[v.Slot] = it
		} else {
			p.SyncInventory()
		}
	case *protocol.ClientCommand:
		for _, h := range p.s.Hooks.ClientCommand {
			h(p, v.Action)
		}
	}
}

func finite(v protocol.Vec3) bool {
	l := math.Abs(v.X) + math.Abs(v.Y) + math.Abs(v.Z)
	return !math.IsNaN(l) && !math.IsInf(l, 0)
}

// look is the rotation kept for one the client sent: the pitch stops at
// straight up or down and a non-finite value changes nothing. ok reports that
// it was already one a vanilla client can send.
func look(from protocol.Location, yaw, pitch float32) (y, x float32, ok bool) {
	if !finite(protocol.Vec3{X: float64(yaw), Y: float64(pitch)}) {
		return from.Yaw, from.Pitch, false
	}
	x = max(-90, min(90, pitch))
	return yaw, x, x == pitch
}

func (p *Player) handleMove(m *protocol.PlayerMove) {
	if p.pendingTeleport != 0 {
		return
	}
	from, to := p.loc, p.loc
	if m.HasPos {
		to.Vec3 = m.Pos
	}
	valid := true
	if m.HasRot {
		to.Yaw, to.Pitch, valid = look(from, m.Yaw, m.Pitch)
	}
	if !finite(to.Vec3) || math.Abs(to.X) > 3e7 || math.Abs(to.Z) > 3e7 || math.Abs(to.Y) > 2e7 || to.Distance(from.Vec3) > 100 {
		p.sendPosition(from)
		return
	}
	p.moved = true
	if p.vehicle != nil { // the vehicle moves them
		p.loc.Yaw, p.loc.Pitch = to.Yaw, to.Pitch
		return
	}
	if p.restricted {
		p.loc.Yaw, p.loc.Pitch = to.Yaw, to.Pitch
		if to.Distance(p.anchor.Vec3) > 0.3 && p.ticks%5 == 0 {
			p.loc.Vec3 = p.anchor.Vec3
			p.sendPosition(p.loc)
		}
		return
	}
	ev := &MoveEvent{Player: p, From: from, To: to, OnGround: m.OnGround}
	for _, h := range p.s.Hooks.Move {
		h(ev)
	}
	// A hook may also have teleported the player.
	if p.pendingTeleport != 0 {
		return
	}
	if ev.Cancelled {
		p.sendPosition(from)
		return
	}
	p.dy = ev.To.Y - p.loc.Y
	p.stride, p.strideAt = math.Hypot(ev.To.X-p.loc.X, ev.To.Z-p.loc.Z), p.ticks
	p.loc, p.onGround = ev.To, ev.OnGround
	if p.checkVoid() {
		return
	}
	if !valid {
		p.sendPosition(p.loc) // turns their own camera back too
	}
	p.updateChunks()
}

func (p *Player) handleChat(line string) {
	if strings.HasPrefix(line, "/") {
		p.Penalize(commandCost)
		name, _, _ := strings.Cut(line[1:], " ")
		if p.restricted && !p.allowed[strings.ToLower(name)] {
			p.Message(protocol.C("red", "Faça login primeiro."))
			return
		}
		p.s.Commands.dispatch(p, cleanChat(line), p.Message)
		return
	}
	msg := cleanChat(line)
	if msg == "" {
		return
	}
	p.Penalize(commandCost)
	if p.restricted {
		p.Message(protocol.C("red", "Faça login primeiro."))
		return
	}
	ev := &ChatEvent{Player: p, Message: msg}
	for _, h := range p.s.Hooks.Chat {
		h(ev)
	}
	if !ev.Cancelled {
		p.s.log.Info("chat", "name", p.name, "message", ev.Message)
		p.s.Publish(Event{Kind: EventChat, Channel: "global", Player: p.name, UUID: p.uuid, World: p.Entity.world.name, Message: ev.Message})
		for _, to := range p.s.Players() {
			to.Send(to.chatPacket(p, ev.Message))
		}
	}
}

func (p *Player) handleAction(a protocol.ActionKind) {
	switch a {
	case protocol.StartSneaking:
		p.sneaking = true
		if v := p.vehicle; v != nil && !v.KeepPassengers {
			p.Dismount()
		}
	case protocol.StopSneaking:
		p.sneaking = false
	case protocol.StartSprinting:
		p.sprinting = true
	case protocol.StopSprinting:
		p.sprinting = false
	}
	p.UpdateMeta(func(m *protocol.Metadata) {
		m.Flags &^= protocol.FlagSneaking | protocol.FlagSprinting
		m.Pose = protocol.PoseStanding
		if p.sneaking {
			m.Flags |= protocol.FlagSneaking
			m.Pose = protocol.PoseSneaking
		}
		if p.sprinting {
			m.Flags |= protocol.FlagSprinting
		}
	})
	for _, h := range p.s.Hooks.Action {
		h(p, a)
	}
}

// Eye is the position of the player's eyes.
func (p *Player) Eye() protocol.Vec3 {
	h := 1.62
	if p.meta.Pose == protocol.PoseSneaking {
		h = 1.27
	}
	return p.loc.Add(protocol.Vec3{Y: h})
}

func (p *Player) canAct() bool { return !p.restricted && p.GameMode() != protocol.Spectator }

func (p *Player) handleUseEntity(v *protocol.UseEntity) {
	t := p.viewing[v.Target] // only entities the client can see
	if t == nil || t.dead || !p.canAct() || p.health <= 0 || p.Eye().Distance(t.loc.Vec3) > maxReach+1 {
		return
	}
	ev := &InteractEvent{Player: p, Target: t, Hand: v.Hand}
	switch v.Action {
	case protocol.UseInteract:
		p.fire(ev, p.s.Hooks.Interact, t.OnInteract)
		if v.Hand == protocol.MainHand {
			p.click(ev)
		}
	case protocol.UseInteractAt:
	default:
		// Read before the hooks, which may change the sword or move the target.
		sweeps, box := p.sweeps(), t.Box()
		p.swungAt = p.ticks
		p.fire(ev, p.s.Hooks.Attack, t.OnAttack)
		p.click(ev)
		if sweeps && !ev.Cancelled {
			p.sweep(t, box, v.Hand)
		}
	}
}

func (p *Player) click(ev *InteractEvent) {
	if t := ev.Target; t.OnClick != nil && !ev.Cancelled && t.Alive() {
		t.guard(func() { t.OnClick(ev) })
	}
}

// fire runs the hooks and then the entity's own callback.
func (p *Player) fire(ev *InteractEvent, hooks []func(*InteractEvent), own func(*InteractEvent)) {
	for _, h := range hooks {
		h(ev)
	}
	if t := ev.Target; own != nil && !ev.Cancelled && t.Alive() {
		t.guard(func() { own(ev) })
	}
}

func (p *Player) inReach(b protocol.BlockPos) bool { return p.Eye().Distance(b.Center()) <= maxReach }

func (p *Player) handleDig(v *protocol.PlayerDig) {
	switch v.Status {
	case protocol.DigStart, protocol.DigCancel, protocol.DigFinish:
	case protocol.ReleaseUse:
		if p.using {
			for _, h := range p.s.Hooks.ReleaseUse {
				h(p)
			}
			p.stopUsing()
		}
		return
	case protocol.Stab:
		if p.canAct() {
			for _, h := range p.s.Hooks.Stab {
				h(p)
			}
		}
		return
	case protocol.DropItem, protocol.DropStack, protocol.SwapHands:
		ev := &ItemEvent{Player: p, Status: v.Status, Cancel: Cancel{v.Status != protocol.SwapHands || !p.canAct()}}
		for _, h := range p.s.Hooks.Item {
			h(ev)
		}
		main := SlotHotbar + p.inv.held
		switch {
		case ev.Cancelled:
		case v.Status == protocol.SwapHands:
			p.inv.slots[main], p.inv.slots[SlotOffhand] = p.inv.slots[SlotOffhand], p.inv.slots[main]
			p.stopUsing()
		case v.Status == protocol.DropStack:
			p.inv.slots[main] = protocol.ItemStack{}
		default:
			if p.inv.slots[main].Count--; p.inv.slots[main].Count <= 0 {
				p.inv.slots[main] = protocol.ItemStack{}
			}
		}
		p.sendSlot(main)
		p.sendSlot(SlotOffhand)
		return
	default:
		return
	}
	w := p.Entity.world
	state := w.Block(v.Pos)
	ack := func(ok bool) {
		p.Send(&protocol.DigAck{Pos: v.Pos, State: w.Block(v.Pos), Status: v.Status, Success: ok})
	}
	mode := p.GameMode()
	allowed := p.canAct() && mode != protocol.Adventure && p.inReach(v.Pos) && !p.protected()
	ev := &DigEvent{Player: p, Pos: v.Pos, State: state, Status: v.Status, Cancel: Cancel{!allowed}}
	if allowed && v.Status != protocol.DigCancel {
		for _, h := range p.s.Hooks.Dig {
			h(ev)
		}
	}
	// A block the held tool breaks within a tick gets no DigFinish.
	breaks := v.Status == protocol.DigFinish || v.Status == protocol.DigStart && (mode == protocol.Creative || p.instaBreaks(state))
	switch {
	case ev.Cancelled || breaks && mode != protocol.Creative && mcdata.Hardness(state) < 0:
		ack(false)
		p.Send(&protocol.BlockChange{Pos: v.Pos, State: state})
	case breaks && state != 0:
		w.SetBlock(v.Pos, 0)
		w.BreakEffect(v.Pos, state, p)
		ack(true)
		for _, h := range p.s.Hooks.Broken {
			h(p, v.Pos, state)
		}
	default:
		ack(true)
	}
}

func replaceable(state uint16) bool {
	switch mcdata.BlockName(state) {
	case "air", "cave_air", "void_air", "water", "lava", "grass", "tall_grass", "fern", "large_fern", "dead_bush", "fire", "vine":
		return true
	case "snow":
		return mcdata.Property(state, "layers") == "1"
	}
	return false
}

// face turns containers to the player, and hoppers to the clicked block.
func face(state uint16, v *protocol.PlayerPlace, yaw float32) uint16 {
	toPlayer := [4]string{"north", "east", "south", "west"}[int(math.Floor(float64(yaw)/90+0.5))&3]
	switch mcdata.BlockName(state) {
	case "chest", "trapped_chest", "furnace", "blast_furnace", "smoker", "barrel", "dispenser", "dropper":
		return mcdata.With(state, "facing", toPlayer)
	case "hopper":
		into := map[protocol.Face]string{protocol.FaceNorth: "south", protocol.FaceSouth: "north",
			protocol.FaceWest: "east", protocol.FaceEast: "west"}[v.Face]
		if into == "" {
			into = "down"
		}
		return mcdata.With(state, "facing", into)
	}
	return state
}

// orient picks block state properties from where and how it was clicked.
func orient(state uint16, v *protocol.PlayerPlace, yaw float32) uint16 {
	if mcdata.Property(state, "axis") != "" {
		axis := "y"
		switch v.Face {
		case protocol.FaceEast, protocol.FaceWest:
			axis = "x"
		case protocol.FaceNorth, protocol.FaceSouth:
			axis = "z"
		}
		state = mcdata.With(state, "axis", axis)
	}
	state = face(state, v, yaw)
	upper := v.Face == protocol.FaceBottom || v.Face != protocol.FaceTop && v.Cursor.Y > 0.5
	name := mcdata.BlockName(state)
	switch {
	case strings.HasSuffix(name, "_slab") && upper:
		state = mcdata.With(state, "type", "top")
	case strings.HasSuffix(name, "_stairs"):
		dirs := [4]string{"south", "west", "north", "east"}
		state = mcdata.With(state, "facing", dirs[int(math.Floor(float64(yaw)/90+0.5))&3])
		if upper {
			state = mcdata.With(state, "half", "top")
		}
	}
	return state
}

func (p *Player) handlePlace(v *protocol.PlayerPlace) {
	if v.Face < 0 || v.Face > 5 || v.Hand < 0 || v.Hand > 1 {
		return
	}
	w := p.Entity.world
	item, slot := p.inv.Hand(v.Hand)
	target := v.Pos
	if !replaceable(w.Block(v.Pos)) {
		target = v.Pos.Offset(v.Face)
	}
	// deny restores what the client predicted.
	deny := func() {
		for _, b := range []protocol.BlockPos{v.Pos, v.Pos.Offset(v.Face)} {
			p.Send(&protocol.BlockChange{Pos: b, State: w.Block(b)})
		}
		p.sendSlot(slot)
	}
	if !p.canAct() || !p.inReach(v.Pos) {
		deny()
		return
	}
	p.blockUse = blockUse{at: p.ticks, hand: v.Hand, set: true}
	use := &UseEvent{Player: p, Hand: v.Hand, Item: item, Block: v}
	for _, h := range p.s.Hooks.Use {
		h(use)
	}
	if use.Cancelled {
		deny()
		return
	}
	if item.Empty() {
		return
	}
	state, isBlock := mcdata.ItemBlock(item.ID)
	if !isBlock {
		return
	}
	state = orient(state, v, p.loc.Yaw)
	if mcdata.BlockName(state) == "barrel" || mcdata.BlockName(state) == "dispenser" || mcdata.BlockName(state) == "dropper" {
		if p.loc.Pitch > 45 {
			state = mcdata.With(state, "facing", "up")
		} else if p.loc.Pitch < -45 {
			state = mcdata.With(state, "facing", "down")
		}
	}
	if p.protected() || p.GameMode() == protocol.Adventure || target.Y < 0 || target.Y >= world.Height || !replaceable(w.Block(target)) || w.Block(v.Pos) == 0 {
		deny()
		return
	}
	for _, e := range w.entities {
		if e.dead || e.player == nil && !e.living() || e.player != nil && e.player.GameMode() == protocol.Spectator {
			continue
		}
		box := e.Box()
		for _, b := range mcdata.Collision(state) {
			x, y, z := float64(target.X), float64(target.Y), float64(target.Z)
			if box.Intersects(world.AABB{Min: protocol.Vec3{X: x + b.MinX, Y: y + b.MinY, Z: z + b.MinZ},
				Max: protocol.Vec3{X: x + b.MaxX, Y: y + b.MaxY, Z: z + b.MaxZ}}) {
				deny()
				return
			}
		}
	}
	ev := &PlaceEvent{Player: p, Pos: target, Against: v.Pos, State: state, Hand: v.Hand, Item: item}
	for _, h := range p.s.Hooks.Place {
		h(ev)
	}
	if ev.Cancelled {
		deny()
		return
	}
	w.SetBlock(target, ev.State)
	if p.GameMode() == protocol.Survival {
		item.Count--
		p.inv.Set(slot, item)
	}
}

var usable = map[string]bool{"bow": true, "crossbow": true, "shield": true, "trident": true,
	"golden_apple": true, "enchanted_golden_apple": true, "cooked_beef": true, "bread": true, "potion": true,
	"goat_horn": true, "wooden_spear": true, "stone_spear": true, "copper_spear": true, "iron_spear": true,
	"golden_spear": true, "diamond_spear": true, "netherite_spear": true}

// handleUse runs Use hooks. Restricted players never use items; spectators
// reach the hooks so menu items work.
func (p *Player) handleUse(hand protocol.Hand) {
	if hand < 0 || hand > 1 || p.restricted {
		return
	}
	item, _ := p.inv.Hand(hand)
	ev := &UseEvent{Player: p, Hand: hand, Item: item,
		Repeat: p.blockUse.set && p.blockUse.hand == hand && p.ticks-p.blockUse.at <= 1}
	p.blockUse.set = false
	for _, h := range p.s.Hooks.Use {
		h(ev)
	}
	if !ev.Cancelled && p.canAct() && !item.Empty() && usable[mcdata.ItemName(item.ID)] {
		p.using, p.useTicks = true, 0
		p.UpdateMeta(func(m *protocol.Metadata) {
			m.HandState = protocol.HandActive
			if hand == protocol.OffHand {
				m.HandState |= protocol.HandOffhand
			}
		})
	}
}

// Using reports eating, aiming or blocking.
func (p *Player) Using() bool { return p.using }

// StopUsing interrupts eating, aiming or blocking.
func (p *Player) StopUsing() { p.stopUsing() }

func (p *Player) stopUsing() {
	if p.using {
		p.using, p.useTicks = false, 0
		p.UpdateMeta(func(m *protocol.Metadata) { m.HandState = 0 })
	}
}

func (p *Player) handleClick(c *protocol.ClickWindow) {
	if !p.restricted {
		for _, h := range p.s.Hooks.Click {
			if h(p, c) {
				return
			}
		}
	}
	p.SyncInventory()
}
