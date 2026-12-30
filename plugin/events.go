package plugin

import (
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// The events of the server, one for each server.Hooks field. Those the server
// package already declares are used as they are; the rest are here. Listen to
// them with Listen or with the On methods of Context, which are shortcuts to
// it. The goroutine of each is the one of the hook (see server.Hooks); Player
// and World may only be changed there or with Player.Do and World.Post. Events
// with Cancel may arrive already cancelled. A player that joined before the
// plugin loaded has no join event: see Server.Players.

// PluginEnableEvent follows the enabling of a plugin. Do not load or unload
// from its listeners.
type PluginEnableEvent struct{ Name string }

// PluginDisableEvent comes before a plugin is unloaded, which hears it too. Do
// not load or unload from its listeners.
type PluginDisableEvent struct{ Name string }

// PlayerJoinEvent runs on the coordinator when a player joins.
type PlayerJoinEvent struct {
	Player *server.Player
}

// PlayerQuitEvent runs on the coordinator when a player leaves.
type PlayerQuitEvent struct {
	Player *server.Player
}

// InboundEvent sees every decoded packet on the network thread, before it is queued.
type InboundEvent struct {
	server.Cancel // cancel to drop or hide
	Player        *server.Player
	Packet        protocol.Packet
}

// EnterWorldEvent runs when a player enters a world.
type EnterWorldEvent struct {
	Player *server.Player
	World  *server.World
}

// LeaveWorldEvent runs when a player leaves a world.
type LeaveWorldEvent struct {
	Player *server.Player
	World  *server.World
}

// PacketEvent sees packets on the world goroutine.
type PacketEvent struct {
	server.Cancel // cancel to drop or hide
	Player        *server.Player
	Packet        protocol.Packet
}

// ActivityEvent runs when a packet shows the player did something.
type ActivityEvent struct {
	Player *server.Player
}

// ListedEvent decides whether Other is suggested to Viewer in commands.
type ListedEvent struct {
	server.Cancel // cancel to drop or hide
	Viewer        *server.Player
	Other         *server.Player
}

// TeleportEvent runs when a player is teleported.
type TeleportEvent struct {
	Player *server.Player
	To     protocol.Location
}

// VelocityEvent runs when a player is pushed.
type VelocityEvent struct {
	Player   *server.Player
	Velocity protocol.Vec3
}

// AttackEvent runs on a hit on an entity.
type AttackEvent struct{ *server.InteractEvent }

// InteractEvent runs on a right click on an entity.
type InteractEvent struct{ *server.InteractEvent }

// SwingEvent runs when the arm swings.
type SwingEvent struct {
	Player *server.Player
	Hand   protocol.Hand
}

// StabEvent runs on a spear jab (1.21.11+).
type StabEvent struct {
	Player *server.Player
}

// BrokenEvent runs after a player broke a block.
type BrokenEvent struct {
	Player *server.Player
	Pos    protocol.BlockPos
	State  uint16
}

// ReleaseUseEvent runs when a held use (bow, food) is released.
type ReleaseUseEvent struct {
	Player *server.Player
}

// HeldSlotEvent runs when the held slot changes.
type HeldSlotEvent struct {
	Player *server.Player
	Slot   int
}

// ActionEvent runs on sneak, sprint and the like.
type ActionEvent struct {
	Player *server.Player
	Action protocol.ActionKind
}

// ClickEvent sees every window click.
type ClickEvent struct {
	Player  *server.Player
	Click   *protocol.ClickWindow
	Handled bool // set if the click was dealt with
}

// ClosedEvent runs when the client closes a window.
type ClosedEvent struct {
	Player *server.Player
	Window byte
}

// ClientCommandEvent runs on a client command, such as the respawn button.
type ClientCommandEvent struct {
	Player  *server.Player
	Command int32
}

// SkinChangedEvent runs after a skin change.
type SkinChangedEvent struct {
	Player *server.Player
}

// CriterionEvent runs for each criterion of an advancement newly done.
type CriterionEvent struct {
	Player   *server.Player
	Progress server.AdvancementProgress // the row to save
}

// AdvancementEvent runs when a player completes an advancement.
type AdvancementEvent struct {
	Player *server.Player
	ID     string
}

// TickEvent runs on every tick of every world.
type TickEvent struct {
	World *server.World
}

// WorldRemovedEvent runs once a removed world sent its players away.
type WorldRemovedEvent struct {
	World *server.World
}

// CanSeeEvent decides whether Viewer sees Target.
type CanSeeEvent struct {
	server.Cancel // cancel to drop or hide
	Viewer        *server.Player
	Target        *server.Entity
}

// WorldPanicEvent runs after a panic in a world.
type WorldPanicEvent struct {
	World *server.World
	Value any
}

// OnPreJoin runs on the coordinator before the player enters its first world.
func (c *Context) OnPreJoin(fn func(*server.JoinEvent), at ...Priority) {
	Listen(c, fn, at...)
}

// OnJoin runs on the coordinator when a player joins.
func (c *Context) OnJoin(fn func(p *server.Player), at ...Priority) {
	Listen(c, func(e *PlayerJoinEvent) { fn(e.Player) }, at...)
}

// OnQuit runs on the coordinator when a player leaves.
func (c *Context) OnQuit(fn func(p *server.Player), at ...Priority) {
	Listen(c, func(e *PlayerQuitEvent) { fn(e.Player) }, at...)
}

// OnInbound sees every decoded packet on the network thread, before it is queued. False cancels it.
func (c *Context) OnInbound(fn func(p *server.Player, packet protocol.Packet) bool, at ...Priority) {
	Listen(c, func(e *InboundEvent) {
		if !e.Cancelled && !fn(e.Player, e.Packet) {
			e.Cancelled = true
		}
	}, at...)
}

// OnEnterWorld runs when a player enters a world.
func (c *Context) OnEnterWorld(fn func(p *server.Player, world *server.World), at ...Priority) {
	Listen(c, func(e *EnterWorldEvent) { fn(e.Player, e.World) }, at...)
}

// OnLeaveWorld runs when a player leaves a world.
func (c *Context) OnLeaveWorld(fn func(p *server.Player, world *server.World), at ...Priority) {
	Listen(c, func(e *LeaveWorldEvent) { fn(e.Player, e.World) }, at...)
}

// OnPacket sees packets on the world goroutine. False cancels it.
func (c *Context) OnPacket(fn func(p *server.Player, packet protocol.Packet) bool, at ...Priority) {
	Listen(c, func(e *PacketEvent) {
		if !e.Cancelled && !fn(e.Player, e.Packet) {
			e.Cancelled = true
		}
	}, at...)
}

// OnActivity runs when a packet shows the player did something.
func (c *Context) OnActivity(fn func(p *server.Player), at ...Priority) {
	Listen(c, func(e *ActivityEvent) { fn(e.Player) }, at...)
}

// OnListed decides whether Other is suggested to Viewer in commands. False cancels it.
func (c *Context) OnListed(fn func(viewer *server.Player, other *server.Player) bool, at ...Priority) {
	Listen(c, func(e *ListedEvent) {
		if !e.Cancelled && !fn(e.Viewer, e.Other) {
			e.Cancelled = true
		}
	}, at...)
}

// OnMove runs on each client movement.
func (c *Context) OnMove(fn func(*server.MoveEvent), at ...Priority) {
	Listen(c, fn, at...)
}

// OnTeleport runs when a player is teleported.
func (c *Context) OnTeleport(fn func(p *server.Player, to protocol.Location), at ...Priority) {
	Listen(c, func(e *TeleportEvent) { fn(e.Player, e.To) }, at...)
}

// OnVelocity runs when a player is pushed.
func (c *Context) OnVelocity(fn func(p *server.Player, velocity protocol.Vec3), at ...Priority) {
	Listen(c, func(e *VelocityEvent) { fn(e.Player, e.Velocity) }, at...)
}

// OnAttack runs on a hit on an entity.
func (c *Context) OnAttack(fn func(*server.InteractEvent), at ...Priority) {
	Listen(c, func(e *AttackEvent) { fn(e.InteractEvent) }, at...)
}

// OnInteract runs on a right click on an entity.
func (c *Context) OnInteract(fn func(*server.InteractEvent), at ...Priority) {
	Listen(c, func(e *InteractEvent) { fn(e.InteractEvent) }, at...)
}

// OnSwing runs when the arm swings.
func (c *Context) OnSwing(fn func(p *server.Player, hand protocol.Hand), at ...Priority) {
	Listen(c, func(e *SwingEvent) { fn(e.Player, e.Hand) }, at...)
}

// OnStab runs on a spear jab (1.21.11+).
func (c *Context) OnStab(fn func(p *server.Player), at ...Priority) {
	Listen(c, func(e *StabEvent) { fn(e.Player) }, at...)
}

// OnDig runs on a dig start or finish.
func (c *Context) OnDig(fn func(*server.DigEvent), at ...Priority) {
	Listen(c, fn, at...)
}

// OnBroken runs after a player broke a block.
func (c *Context) OnBroken(fn func(p *server.Player, pos protocol.BlockPos, state uint16), at ...Priority) {
	Listen(c, func(e *BrokenEvent) { fn(e.Player, e.Pos, e.State) }, at...)
}

// OnPlace runs before a block is placed.
func (c *Context) OnPlace(fn func(*server.PlaceEvent), at ...Priority) {
	Listen(c, fn, at...)
}

// OnUse runs on a right click, in the air or on a block.
func (c *Context) OnUse(fn func(*server.UseEvent), at ...Priority) {
	Listen(c, fn, at...)
}

// OnReleaseUse runs when a held use (bow, food) is released.
func (c *Context) OnReleaseUse(fn func(p *server.Player), at ...Priority) {
	Listen(c, func(e *ReleaseUseEvent) { fn(e.Player) }, at...)
}

// OnHeldSlot runs when the held slot changes.
func (c *Context) OnHeldSlot(fn func(p *server.Player, slot int), at ...Priority) {
	Listen(c, func(e *HeldSlotEvent) { fn(e.Player, e.Slot) }, at...)
}

// OnAction runs on sneak, sprint and the like.
func (c *Context) OnAction(fn func(p *server.Player, action protocol.ActionKind), at ...Priority) {
	Listen(c, func(e *ActionEvent) { fn(e.Player, e.Action) }, at...)
}

// OnItem runs on a drop or hand swap.
func (c *Context) OnItem(fn func(*server.ItemEvent), at ...Priority) {
	Listen(c, fn, at...)
}

// OnChat runs on a chat line.
func (c *Context) OnChat(fn func(*server.ChatEvent), at ...Priority) {
	Listen(c, fn, at...)
}

// OnCommand runs before any command, the console's included.
func (c *Context) OnCommand(fn func(*server.CommandEvent), at ...Priority) {
	Listen(c, fn, at...)
}

// OnClick sees every window click. True means handled.
func (c *Context) OnClick(fn func(p *server.Player, click *protocol.ClickWindow) bool, at ...Priority) {
	Listen(c, func(e *ClickEvent) {
		if !e.Handled {
			e.Handled = fn(e.Player, e.Click)
		}
	}, at...)
}

// OnClosed runs when the client closes a window.
func (c *Context) OnClosed(fn func(p *server.Player, window byte), at ...Priority) {
	Listen(c, func(e *ClosedEvent) { fn(e.Player, e.Window) }, at...)
}

// OnClientCommand runs on a client command, such as the respawn button.
func (c *Context) OnClientCommand(fn func(p *server.Player, command int32), at ...Priority) {
	Listen(c, func(e *ClientCommandEvent) { fn(e.Player, e.Command) }, at...)
}

// OnSkinChanged runs after a skin change.
func (c *Context) OnSkinChanged(fn func(p *server.Player), at ...Priority) {
	Listen(c, func(e *SkinChangedEvent) { fn(e.Player) }, at...)
}

// OnCriterion runs for each criterion newly done.
func (c *Context) OnCriterion(fn func(p *server.Player, row server.AdvancementProgress), at ...Priority) {
	Listen(c, func(e *CriterionEvent) { fn(e.Player, e.Progress) }, at...)
}

// OnAdvancement runs when a player completes an advancement.
func (c *Context) OnAdvancement(fn func(p *server.Player, id string), at ...Priority) {
	Listen(c, func(e *AdvancementEvent) { fn(e.Player, e.ID) }, at...)
}

// OnTick runs on every tick of every world.
func (c *Context) OnTick(fn func(world *server.World), at ...Priority) {
	Listen(c, func(e *TickEvent) { fn(e.World) }, at...)
}

// OnWorldRemoved runs once a removed world sent its players away.
func (c *Context) OnWorldRemoved(fn func(world *server.World), at ...Priority) {
	Listen(c, func(e *WorldRemovedEvent) { fn(e.World) }, at...)
}

// OnCanSee decides whether Viewer sees Target. False cancels it.
func (c *Context) OnCanSee(fn func(viewer *server.Player, target *server.Entity) bool, at ...Priority) {
	Listen(c, func(e *CanSeeEvent) {
		if !e.Cancelled && !fn(e.Viewer, e.Target) {
			e.Cancelled = true
		}
	}, at...)
}

// OnWorldPanic runs after a panic in a world.
func (c *Context) OnWorldPanic(fn func(world *server.World, value any), at ...Priority) {
	Listen(c, func(e *WorldPanicEvent) { fn(e.World, e.Value) }, at...)
}
