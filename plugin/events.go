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
// with Cancel may arrive already cancelled. A listener returns false to stop the
// chain (see Listen). A player that joined before the plugin loaded has no join
// event: see Server.Players.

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

// BlockDropEvent is a block broken by a circuit about to drop.
type BlockDropEvent struct {
	World *server.World
	Pos   protocol.BlockPos
	State uint16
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

// MerchantCloseEvent runs when a trading window closes. Opening it is a
// server.MerchantEvent, and each exchange a server.TradeEvent.
type MerchantCloseEvent struct {
	Player   *server.Player
	Merchant *server.Merchant
}

// TradeSelectEvent runs when a player picks an offer of a merchant.
type TradeSelectEvent struct {
	Player   *server.Player
	Merchant *server.Merchant
	Index    int
}

// TradedEvent runs after an exchange with a merchant: save it here.
type TradedEvent struct{ *server.TradeEvent }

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
func (c *Context) OnPreJoin(fn func(*server.JoinEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnJoin runs on the coordinator when a player joins.
func (c *Context) OnJoin(fn func(p *server.Player) bool, at ...Priority) {
	Listen(c, func(e *PlayerJoinEvent) bool { return fn(e.Player) }, at...)
}

// OnQuit runs on the coordinator when a player leaves.
func (c *Context) OnQuit(fn func(p *server.Player) bool, at ...Priority) {
	Listen(c, func(e *PlayerQuitEvent) bool { return fn(e.Player) }, at...)
}

// OnInbound sees every decoded packet on the network thread, before it is queued.
func (c *Context) OnInbound(fn func(p *server.Player, packet protocol.Packet) bool, at ...Priority) {
	Listen(c, func(e *InboundEvent) bool { return fn(e.Player, e.Packet) }, at...)
}

// OnEnterWorld runs when a player enters a world.
func (c *Context) OnEnterWorld(fn func(p *server.Player, world *server.World) bool, at ...Priority) {
	Listen(c, func(e *EnterWorldEvent) bool { return fn(e.Player, e.World) }, at...)
}

// OnLeaveWorld runs when a player leaves a world.
func (c *Context) OnLeaveWorld(fn func(p *server.Player, world *server.World) bool, at ...Priority) {
	Listen(c, func(e *LeaveWorldEvent) bool { return fn(e.Player, e.World) }, at...)
}

// OnPacket sees packets on the world goroutine.
func (c *Context) OnPacket(fn func(p *server.Player, packet protocol.Packet) bool, at ...Priority) {
	Listen(c, func(e *PacketEvent) bool { return fn(e.Player, e.Packet) }, at...)
}

// OnActivity runs when a packet shows the player did something.
func (c *Context) OnActivity(fn func(p *server.Player) bool, at ...Priority) {
	Listen(c, func(e *ActivityEvent) bool { return fn(e.Player) }, at...)
}

// OnListed decides whether Other is suggested to Viewer in commands.
func (c *Context) OnListed(fn func(viewer *server.Player, other *server.Player) bool, at ...Priority) {
	Listen(c, func(e *ListedEvent) bool { return fn(e.Viewer, e.Other) }, at...)
}

// OnMove runs on each client movement.
func (c *Context) OnMove(fn func(*server.MoveEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnTeleport runs when a player is teleported.
func (c *Context) OnTeleport(fn func(p *server.Player, to protocol.Location) bool, at ...Priority) {
	Listen(c, func(e *TeleportEvent) bool { return fn(e.Player, e.To) }, at...)
}

// OnVelocity runs when a player is pushed.
func (c *Context) OnVelocity(fn func(p *server.Player, velocity protocol.Vec3) bool, at ...Priority) {
	Listen(c, func(e *VelocityEvent) bool { return fn(e.Player, e.Velocity) }, at...)
}

// OnAttack runs on a hit on an entity.
func (c *Context) OnAttack(fn func(*server.InteractEvent) bool, at ...Priority) {
	Listen(c, func(e *AttackEvent) bool { return fn(e.InteractEvent) }, at...)
}

// OnInteract runs on a right click on an entity.
func (c *Context) OnInteract(fn func(*server.InteractEvent) bool, at ...Priority) {
	Listen(c, func(e *InteractEvent) bool { return fn(e.InteractEvent) }, at...)
}

// OnSwing runs when the arm swings.
func (c *Context) OnSwing(fn func(p *server.Player, hand protocol.Hand) bool, at ...Priority) {
	Listen(c, func(e *SwingEvent) bool { return fn(e.Player, e.Hand) }, at...)
}

// OnStab runs on a spear jab (1.21.11+).
func (c *Context) OnStab(fn func(p *server.Player) bool, at ...Priority) {
	Listen(c, func(e *StabEvent) bool { return fn(e.Player) }, at...)
}

// OnDig runs on a dig start or finish.
func (c *Context) OnDig(fn func(*server.DigEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnBroken runs after a player broke a block.
func (c *Context) OnBroken(fn func(p *server.Player, pos protocol.BlockPos, state uint16) bool, at ...Priority) {
	Listen(c, func(e *BrokenEvent) bool { return fn(e.Player, e.Pos, e.State) }, at...)
}

// OnPlace runs before a block is placed.
func (c *Context) OnPlace(fn func(*server.PlaceEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnUse runs on a right click, in the air or on a block.
func (c *Context) OnUse(fn func(*server.UseEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnReleaseUse runs when a held use (bow, food) is released.
func (c *Context) OnReleaseUse(fn func(p *server.Player) bool, at ...Priority) {
	Listen(c, func(e *ReleaseUseEvent) bool { return fn(e.Player) }, at...)
}

// OnHeldSlot runs when the held slot changes.
func (c *Context) OnHeldSlot(fn func(p *server.Player, slot int) bool, at ...Priority) {
	Listen(c, func(e *HeldSlotEvent) bool { return fn(e.Player, e.Slot) }, at...)
}

// OnAction runs on sneak, sprint and the like.
func (c *Context) OnAction(fn func(p *server.Player, action protocol.ActionKind) bool, at ...Priority) {
	Listen(c, func(e *ActionEvent) bool { return fn(e.Player, e.Action) }, at...)
}

// OnEffect runs before a player gets an effect. False refuses it.
func (c *Context) OnEffect(fn func(*server.EffectEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnEffectAction runs before an active effect acts. False skips that once.
func (c *Context) OnEffectAction(fn func(*server.EffectActionEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnEat runs before a meal ends. False keeps the food.
func (c *Context) OnEat(fn func(*server.EatEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnFoodChange runs before the rules change food or saturation.
func (c *Context) OnFoodChange(fn func(*server.FoodChangeEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnExhaust runs before exhaustion is added.
func (c *Context) OnExhaust(fn func(*server.ExhaustEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnRegen runs before natural regeneration heals.
func (c *Context) OnRegen(fn func(*server.RegenEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnStarve runs before starvation hurts.
func (c *Context) OnStarve(fn func(*server.StarveEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnBlockContact runs before a block hurts or affects who touches it. False
// spares them this time.
func (c *Context) OnBlockContact(fn func(*server.BlockContactEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnRedstone runs before a redstone signal changes a block. False keeps it.
func (c *Context) OnRedstone(fn func(*server.RedstoneEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnPiston runs before a piston extends or retracts. False holds it.
func (c *Context) OnPiston(fn func(*server.PistonEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnNoteBlock runs before a note block sounds. False silences it.
func (c *Context) OnNoteBlock(fn func(*server.NoteEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnRedstoneUse runs before a player uses a lever, button, repeater and the
// like. False refuses it.
func (c *Context) OnRedstoneUse(fn func(*server.RedstoneUseEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnComparatorSignal runs when a comparator reads a block.
func (c *Context) OnComparatorSignal(fn func(*server.ComparatorEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnDispense runs before a dispenser, dropper or crafter acts. False stops it.
func (c *Context) OnDispense(fn func(*server.DispenseEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnTNT runs before TNT lights. False keeps the block.
func (c *Context) OnTNT(fn func(*server.TNTEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnBlockDrop runs before a block the circuit broke drops its item.
func (c *Context) OnBlockDrop(fn func(w *server.World, pos protocol.BlockPos, state uint16) bool, at ...Priority) {
	Listen(c, func(e *BlockDropEvent) bool { return fn(e.World, e.Pos, e.State) }, at...)
}

// OnItem runs on a drop or hand swap.
func (c *Context) OnItem(fn func(*server.ItemEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnChat runs on a chat line.
func (c *Context) OnChat(fn func(*server.ChatEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnCommand runs before any command, the console's included.
func (c *Context) OnCommand(fn func(*server.CommandEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnClick sees every window click. False means handled.
func (c *Context) OnClick(fn func(p *server.Player, click *protocol.ClickWindow) bool, at ...Priority) {
	Listen(c, func(e *ClickEvent) bool { return fn(e.Player, e.Click) }, at...)
}

// OnClosed runs when the client closes a window.
func (c *Context) OnClosed(fn func(p *server.Player, window byte) bool, at ...Priority) {
	Listen(c, func(e *ClosedEvent) bool { return fn(e.Player, e.Window) }, at...)
}

// OnClientCommand runs on a client command, such as the respawn button.
func (c *Context) OnClientCommand(fn func(p *server.Player, command int32) bool, at ...Priority) {
	Listen(c, func(e *ClientCommandEvent) bool { return fn(e.Player, e.Command) }, at...)
}

// OnSkinChanged runs after a skin change.
func (c *Context) OnSkinChanged(fn func(p *server.Player) bool, at ...Priority) {
	Listen(c, func(e *SkinChangedEvent) bool { return fn(e.Player) }, at...)
}

// OnCriterion runs for each criterion newly done.
func (c *Context) OnCriterion(fn func(p *server.Player, row server.AdvancementProgress) bool, at ...Priority) {
	Listen(c, func(e *CriterionEvent) bool { return fn(e.Player, e.Progress) }, at...)
}

// OnAdvancement runs when a player completes an advancement.
func (c *Context) OnAdvancement(fn func(p *server.Player, id string) bool, at ...Priority) {
	Listen(c, func(e *AdvancementEvent) bool { return fn(e.Player, e.ID) }, at...)
}

// OnMerchantOpen runs before a trading window opens. False keeps it shut.
func (c *Context) OnMerchantOpen(fn func(*server.MerchantEvent) bool, at ...Priority) {
	Listen(c, fn, at...)
}

// OnMerchantClose runs when a trading window closes.
func (c *Context) OnMerchantClose(fn func(p *server.Player, m *server.Merchant) bool, at ...Priority) {
	Listen(c, func(e *MerchantCloseEvent) bool { return fn(e.Player, e.Merchant) }, at...)
}

// OnTradeSelect runs when a player picks an offer.
func (c *Context) OnTradeSelect(fn func(p *server.Player, m *server.Merchant, index int) bool, at ...Priority) {
	Listen(c, func(e *TradeSelectEvent) bool { return fn(e.Player, e.Merchant, e.Index) }, at...)
}

// OnTrade runs before an exchange. False refuses it.
func (c *Context) OnTrade(fn func(*server.TradeEvent) bool, at ...Priority) { Listen(c, fn, at...) }

// OnTraded runs after an exchange.
func (c *Context) OnTraded(fn func(*server.TradeEvent) bool, at ...Priority) {
	Listen(c, func(e *TradedEvent) bool { return fn(e.TradeEvent) }, at...)
}

// OnTick runs on every tick of every world.
func (c *Context) OnTick(fn func(world *server.World) bool, at ...Priority) {
	Listen(c, func(e *TickEvent) bool { return fn(e.World) }, at...)
}

// OnWorldRemoved runs once a removed world sent its players away.
func (c *Context) OnWorldRemoved(fn func(world *server.World) bool, at ...Priority) {
	Listen(c, func(e *WorldRemovedEvent) bool { return fn(e.World) }, at...)
}

// OnCanSee decides whether Viewer sees Target.
func (c *Context) OnCanSee(fn func(viewer *server.Player, target *server.Entity) bool, at ...Priority) {
	Listen(c, func(e *CanSeeEvent) bool { return fn(e.Viewer, e.Target) }, at...)
}

// OnWorldPanic runs after a panic in a world.
func (c *Context) OnWorldPanic(fn func(world *server.World, value any) bool, at ...Priority) {
	Listen(c, func(e *WorldPanicEvent) bool { return fn(e.World, e.Value) }, at...)
}
