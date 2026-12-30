package plugin

import (
	"reflect"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// hook installs in the server what turns each hook into an event.
func (m *Manager) hook() {
	h := &m.env.Server.Hooks
	h.PreJoin = append(h.PreJoin, func(ev *server.JoinEvent) { m.fire(ev) })
	h.Join = append(h.Join, func(p *server.Player) {
		emit(m, func() *PlayerJoinEvent { return &PlayerJoinEvent{Player: p} })
	})
	h.Quit = append(h.Quit, func(p *server.Player) {
		emit(m, func() *PlayerQuitEvent { return &PlayerQuitEvent{Player: p} })
	})
	h.Inbound = append(h.Inbound, func(p *server.Player, packet protocol.Packet) bool {
		if len(m.listening(reflect.TypeFor[*InboundEvent]())) == 0 {
			return true
		}
		e := &InboundEvent{Player: p, Packet: packet}
		m.fire(e)
		return !e.Cancelled
	})
	h.EnterWorld = append(h.EnterWorld, func(p *server.Player, world *server.World) {
		emit(m, func() *EnterWorldEvent { return &EnterWorldEvent{Player: p, World: world} })
	})
	h.LeaveWorld = append(h.LeaveWorld, func(p *server.Player, world *server.World) {
		emit(m, func() *LeaveWorldEvent { return &LeaveWorldEvent{Player: p, World: world} })
	})
	h.Packet = append(h.Packet, func(p *server.Player, packet protocol.Packet) bool {
		if len(m.listening(reflect.TypeFor[*PacketEvent]())) == 0 {
			return true
		}
		e := &PacketEvent{Player: p, Packet: packet}
		m.fire(e)
		return !e.Cancelled
	})
	h.Activity = append(h.Activity, func(p *server.Player) {
		emit(m, func() *ActivityEvent { return &ActivityEvent{Player: p} })
	})
	h.Listed = append(h.Listed, func(viewer *server.Player, other *server.Player) bool {
		if len(m.listening(reflect.TypeFor[*ListedEvent]())) == 0 {
			return true
		}
		e := &ListedEvent{Viewer: viewer, Other: other}
		m.fire(e)
		return !e.Cancelled
	})
	h.Move = append(h.Move, func(ev *server.MoveEvent) { m.fire(ev) })
	h.Teleport = append(h.Teleport, func(p *server.Player, to protocol.Location) {
		emit(m, func() *TeleportEvent { return &TeleportEvent{Player: p, To: to} })
	})
	h.Velocity = append(h.Velocity, func(p *server.Player, velocity protocol.Vec3) {
		emit(m, func() *VelocityEvent { return &VelocityEvent{Player: p, Velocity: velocity} })
	})
	h.Attack = append(h.Attack, func(ev *server.InteractEvent) {
		emit(m, func() *AttackEvent { return &AttackEvent{ev} })
	})
	h.Interact = append(h.Interact, func(ev *server.InteractEvent) {
		emit(m, func() *InteractEvent { return &InteractEvent{ev} })
	})
	h.Swing = append(h.Swing, func(p *server.Player, hand protocol.Hand) {
		emit(m, func() *SwingEvent { return &SwingEvent{Player: p, Hand: hand} })
	})
	h.Stab = append(h.Stab, func(p *server.Player) {
		emit(m, func() *StabEvent { return &StabEvent{Player: p} })
	})
	h.Dig = append(h.Dig, func(ev *server.DigEvent) { m.fire(ev) })
	h.Broken = append(h.Broken, func(p *server.Player, pos protocol.BlockPos, state uint16) {
		emit(m, func() *BrokenEvent { return &BrokenEvent{Player: p, Pos: pos, State: state} })
	})
	h.Place = append(h.Place, func(ev *server.PlaceEvent) { m.fire(ev) })
	h.Use = append(h.Use, func(ev *server.UseEvent) { m.fire(ev) })
	h.ReleaseUse = append(h.ReleaseUse, func(p *server.Player) {
		emit(m, func() *ReleaseUseEvent { return &ReleaseUseEvent{Player: p} })
	})
	h.HeldSlot = append(h.HeldSlot, func(p *server.Player, slot int) {
		emit(m, func() *HeldSlotEvent { return &HeldSlotEvent{Player: p, Slot: slot} })
	})
	h.Action = append(h.Action, func(p *server.Player, action protocol.ActionKind) {
		emit(m, func() *ActionEvent { return &ActionEvent{Player: p, Action: action} })
	})
	h.Item = append(h.Item, func(ev *server.ItemEvent) { m.fire(ev) })
	h.Criterion = append(h.Criterion, func(p *server.Player, row server.AdvancementProgress) {
		emit(m, func() *CriterionEvent { return &CriterionEvent{Player: p, Progress: row} })
	})
	h.Advancement = append(h.Advancement, func(p *server.Player, id string) {
		emit(m, func() *AdvancementEvent { return &AdvancementEvent{Player: p, ID: id} })
	})
	h.Chat = append(h.Chat, func(ev *server.ChatEvent) { m.fire(ev) })
	h.Command = append(h.Command, func(ev *server.CommandEvent) { m.fire(ev) })
	h.Click = append(h.Click, func(p *server.Player, click *protocol.ClickWindow) bool {
		if len(m.listening(reflect.TypeFor[*ClickEvent]())) == 0 {
			return false
		}
		e := &ClickEvent{Player: p, Click: click}
		m.fire(e)
		return e.Handled
	})
	h.Closed = append(h.Closed, func(p *server.Player, window byte) {
		emit(m, func() *ClosedEvent { return &ClosedEvent{Player: p, Window: window} })
	})
	h.ClientCommand = append(h.ClientCommand, func(p *server.Player, command int32) {
		emit(m, func() *ClientCommandEvent { return &ClientCommandEvent{Player: p, Command: command} })
	})
	h.SkinChanged = append(h.SkinChanged, func(p *server.Player) {
		emit(m, func() *SkinChangedEvent { return &SkinChangedEvent{Player: p} })
	})
	h.Tick = append(h.Tick, func(world *server.World) {
		emit(m, func() *TickEvent { return &TickEvent{World: world} })
	})
	h.WorldRemoved = append(h.WorldRemoved, func(world *server.World) {
		emit(m, func() *WorldRemovedEvent { return &WorldRemovedEvent{World: world} })
	})
	h.CanSee = append(h.CanSee, func(viewer *server.Player, target *server.Entity) bool {
		if len(m.listening(reflect.TypeFor[*CanSeeEvent]())) == 0 {
			return true
		}
		e := &CanSeeEvent{Viewer: viewer, Target: target}
		m.fire(e)
		return !e.Cancelled
	})
	h.WorldPanic = append(h.WorldPanic, func(world *server.World, value any) {
		emit(m, func() *WorldPanicEvent { return &WorldPanicEvent{World: world, Value: value} })
	})
}
