package server

import (
	"time"

	"github.com/ogudf/guilan/protocol"
)

// Cancel is embedded in events that can be refused.
type Cancel struct{ Cancelled bool }

// SetCancelled refuses the event.
func (c *Cancel) SetCancelled() { c.Cancelled = true }

// JoinEvent lets hooks choose where and how a player enters.
type JoinEvent struct {
	Player     *Player
	World      *World
	Location   protocol.Location // zero value means the world spawn
	GameMode   protocol.GameMode
	Restricted bool     // login room: no moving, building, chat
	Allowed    []string // commands usable while restricted
}

// MoveEvent is a client movement; cancelling snaps the player back.
type MoveEvent struct {
	Cancel
	Player   *Player
	From, To protocol.Location
	OnGround bool
}

// InteractEvent is an attack or right click on an entity.
type InteractEvent struct {
	Cancel
	Player *Player
	Target *Entity
	Hand   protocol.Hand
	// Sweep marks an extra attack of a sword's sweep, by the vanilla rules.
	// Its damage is items.MeleeResult.Sweep and its knockback 0.4. Cancelling
	// it spares only that entity (allies, for instance).
	Sweep bool
}

// DigEvent is a dig start or finish. Cancel to keep the block.
type DigEvent struct {
	Cancel
	Player *Player
	Pos    protocol.BlockPos
	State  uint16
	Status protocol.DigStatus
}

// PlaceEvent is a block about to be placed. State may be changed.
type PlaceEvent struct {
	Cancel
	Player       *Player
	Pos, Against protocol.BlockPos
	State        uint16
	Hand         protocol.Hand
	Item         protocol.ItemStack
}

// UseEvent is a right click: in the air (Block nil) or on a block.
type UseEvent struct {
	Cancel
	Player *Player
	Hand   protocol.Hand
	Item   protocol.ItemStack
	Block  *protocol.PlayerPlace
	// Repeat marks the use in the air that a client sends after one on a
	// block it did nothing with: the same click, already seen with Block set.
	Repeat bool
}

// ChatEvent is a chat line; cancel to deliver it yourself.
type ChatEvent struct {
	Cancel
	Player  *Player
	Message string
}

// CommandEvent is a command about to run, after its permission check; cancel to
// stop it (and answer the sender yourself).
type CommandEvent struct {
	Cancel
	Player  *Player // nil for the console
	Name    string  // as typed, lower case, without the slash
	Command string  // Command.Name of what runs
	Line    string  // text after the name; empty for Secret commands
}

// ItemEvent is a drop or hand swap. Drops start cancelled.
type ItemEvent struct {
	Cancel
	Player *Player
	Status protocol.DigStatus
}

// Hooks are the extension points: see Hook. Register before Start or, with
// Add, at any time. The comment on each block says which goroutine
// calls it.
type Hooks struct {
	// coordinator. Join runs before the player enters its first world.
	PreJoin Hook[func(*JoinEvent) bool]
	Join    Hook[func(*Player) bool]
	Quit    Hook[func(*Player) bool]

	// Inbound runs on the player's group thread for every decoded packet,
	// before it is queued for the world; false drops it. Use only thread-safe
	// methods and your own per player state.
	Inbound Hook[func(*Player, protocol.Packet) bool]

	// goroutine of the player's world
	EnterWorld Hook[func(*Player, *World) bool]
	LeaveWorld Hook[func(*Player, *World) bool]
	Packet     Hook[func(*Player, protocol.Packet) bool] // false drops the packet
	// Activity runs when a packet shows the player did something: walked,
	// looked around, used the inventory, hit, chatted... Not for what the
	// client sends by itself.
	Activity Hook[func(*Player) bool]
	// Listed hides online players from a viewer's command suggestions: all
	// must return true for other to be suggested. Any goroutine.
	Listed     Hook[func(viewer, other *Player) bool]
	Move       Hook[func(*MoveEvent) bool]
	Teleport   Hook[func(*Player, protocol.Location) bool]
	Velocity   Hook[func(*Player, protocol.Vec3) bool]
	Attack     Hook[func(*InteractEvent) bool]
	Interact   Hook[func(*InteractEvent) bool]
	Swing      Hook[func(*Player, protocol.Hand) bool]
	Stab       Hook[func(*Player) bool] // spear jab (1.21.11+)
	Dig        Hook[func(*DigEvent) bool]
	Broken     Hook[func(p *Player, pos protocol.BlockPos, state uint16) bool] // a player broke a block
	Place      Hook[func(*PlaceEvent) bool]
	Use        Hook[func(*UseEvent) bool]
	ReleaseUse Hook[func(*Player) bool]
	HeldSlot   Hook[func(*Player, int) bool]
	// Hunger (see World.Hunger). Eat runs before a meal ends; FoodChange,
	// Exhaust, Regen and Starve before each change by the rules.
	Eat Hook[func(*EatEvent) bool]
	// Effect runs before a player gets an effect; EffectAction before an
	// active effect does something (a poison tick, a heal...). Both cancel.
	Effect       Hook[func(*EffectEvent) bool]
	EffectAction Hook[func(*EffectActionEvent) bool]
	FoodChange   Hook[func(*FoodChangeEvent) bool]
	Exhaust      Hook[func(*ExhaustEvent) bool]
	Regen        Hook[func(*RegenEvent) bool]
	Starve       Hook[func(*StarveEvent) bool]
	// BlockContact runs before a block hurts, burns or affects who touches it
	// (see combat.Options.BlockDamage).
	BlockContact Hook[func(*BlockContactEvent) bool]
	// Redstone (see World.Redstone). Redstone runs before a signal changes a
	// block, Piston before one moves, NoteBlock before one sounds and
	// RedstoneUse before a player flips a lever, presses a button and the
	// like; all cancel. ComparatorSignal asks what a comparator reads from a
	// block.
	Redstone         Hook[func(*RedstoneEvent) bool]
	Piston           Hook[func(*PistonEvent) bool]
	NoteBlock        Hook[func(*NoteEvent) bool]
	RedstoneUse      Hook[func(*RedstoneUseEvent) bool]
	ComparatorSignal Hook[func(*ComparatorEvent) bool]
	// Dispense and TNT run before a dispenser, dropper or crafter acts and
	// before TNT lights; both cancel. BlockDrop asks for the item of a block
	// the circuit broke.
	Dispense  Hook[func(*DispenseEvent) bool]
	TNT       Hook[func(*TNTEvent) bool]
	BlockDrop Hook[func(*World, protocol.BlockPos, uint16) bool]
	Action    Hook[func(*Player, protocol.ActionKind) bool]
	Item      Hook[func(*ItemEvent) bool]
	Chat      Hook[func(*ChatEvent) bool]
	// Command also hears the console, on the coordinator.
	Command Hook[func(*CommandEvent) bool]
	// Click is every window click (menus and own inventory). Return false if
	// handled; otherwise the server restores the client's inventory.
	Click Hook[func(*Player, *protocol.ClickWindow) bool]
	// Closed is a window closed by the client.
	Closed Hook[func(*Player, byte) bool]
	// MerchantOpen, Trade and the three below are run by package containers.
	// Trade runs before an exchange and Traded after it: save the merchant
	// there. TradeSelect is the player picking an offer in the list.
	MerchantOpen  Hook[func(*MerchantEvent) bool]
	MerchantClose Hook[func(*Player, *Merchant) bool]
	TradeSelect   Hook[func(p *Player, m *Merchant, index int) bool]
	Trade         Hook[func(*TradeEvent) bool]
	Traded        Hook[func(*TradeEvent) bool]
	ClientCommand Hook[func(*Player, int32) bool]
	SkinChanged   Hook[func(*Player) bool] // refresh the tab entry here
	// Criterion runs for each criterion newly done: save the row here, without
	// blocking (see Player.Async). Advancement runs when one is completed.
	Criterion   Hook[func(*Player, AdvancementProgress) bool]
	Advancement Hook[func(p *Player, id string) bool]
	Tick        Hook[func(*World) bool]
	// WorldRemoved runs once a removed world has sent its players away: drop
	// what was kept for it.
	WorldRemoved Hook[func(*World) bool]
	// CanSee: all must return true for viewer to see the entity.
	CanSee Hook[func(viewer *Player, target *Entity) bool]
	// WorldPanic runs after a panic in a world's tick or message.
	WorldPanic Hook[func(*World, any) bool]
}

// Event kinds published by the server. Other packages may publish their own.
const (
	EventChat   = "chat"
	EventSystem = "system"
	EventJoin   = "join"
	EventQuit   = "quit"
)

// Event is something observers (chat log, Discord bridge, console) care about.
type Event struct {
	Time    time.Time
	Kind    string
	Channel string // "global", "room", "team", "spectator"; "" if not chat
	Player  string // "" for system events
	UUID    protocol.UUID
	World   string
	Message string
}

// Subscribe returns a stream of events. Publishing never blocks: events are
// dropped when the subscriber's buffer is full. cancel stops delivery (the
// channel is not closed).
func (s *Server) Subscribe(buffer int) (<-chan Event, func()) {
	ch := make(chan Event, buffer)
	s.subMu.Lock()
	defer s.subMu.Unlock()
	s.subs[ch] = struct{}{}
	return ch, func() {
		s.subMu.Lock()
		defer s.subMu.Unlock()
		delete(s.subs, ch)
	}
}

// Publish delivers an event to subscribers (any goroutine, non-blocking).
func (s *Server) Publish(e Event) {
	if e.Time.IsZero() {
		e.Time = time.Now()
	}
	s.subMu.RLock()
	defer s.subMu.RUnlock()
	for ch := range s.subs {
		select {
		case ch <- e:
		default:
		}
	}
}
