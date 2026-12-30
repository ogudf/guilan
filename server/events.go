package server

import (
	"time"

	"github.com/ogudf/guilan/protocol"
)

// Cancel is embedded in events that can be refused.
type Cancel struct{ Cancelled bool }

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

// Hooks are the extension points. Append to them before Start; they are read
// concurrently afterwards. The comment on each block says which goroutine
// calls it.
type Hooks struct {
	// coordinator. Join runs before the player enters its first world.
	PreJoin []func(*JoinEvent)
	Join    []func(*Player)
	Quit    []func(*Player)

	// Inbound runs on the player's group thread for every decoded packet,
	// before it is queued for the world; false drops it. Use only thread-safe
	// methods and your own per player state.
	Inbound []func(*Player, protocol.Packet) bool

	// goroutine of the player's world
	EnterWorld []func(*Player, *World)
	LeaveWorld []func(*Player, *World)
	Packet     []func(*Player, protocol.Packet) bool // false drops the packet
	// Activity runs when a packet shows the player did something: walked,
	// looked around, used the inventory, hit, chatted... Not for what the
	// client sends by itself.
	Activity []func(*Player)
	// Listed hides online players from a viewer's command suggestions: all
	// must return true for other to be suggested. Any goroutine.
	Listed     []func(viewer, other *Player) bool
	Move       []func(*MoveEvent)
	Teleport   []func(*Player, protocol.Location)
	Velocity   []func(*Player, protocol.Vec3)
	Attack     []func(*InteractEvent)
	Interact   []func(*InteractEvent)
	Swing      []func(*Player, protocol.Hand)
	Stab       []func(*Player) // spear jab (1.21.11+)
	Dig        []func(*DigEvent)
	Broken     []func(p *Player, pos protocol.BlockPos, state uint16) // a player broke a block
	Place      []func(*PlaceEvent)
	Use        []func(*UseEvent)
	ReleaseUse []func(*Player)
	HeldSlot   []func(*Player, int)
	Action     []func(*Player, protocol.ActionKind)
	Item       []func(*ItemEvent)
	Chat       []func(*ChatEvent)
	// Command also hears the console, on the coordinator.
	Command []func(*CommandEvent)
	// Click is every window click (menus and own inventory). Return true if
	// handled; otherwise the server restores the client's inventory.
	Click []func(*Player, *protocol.ClickWindow) bool
	// Closed is a window closed by the client.
	Closed        []func(*Player, byte)
	ClientCommand []func(*Player, int32)
	SkinChanged   []func(*Player) // refresh the tab entry here
	// Criterion runs for each criterion newly done: save the row here, without
	// blocking (see Player.Async). Advancement runs when one is completed.
	Criterion   []func(*Player, AdvancementProgress)
	Advancement []func(p *Player, id string)
	Tick        []func(*World)
	// WorldRemoved runs once a removed world has sent its players away: drop
	// what was kept for it.
	WorldRemoved []func(*World)
	// CanSee: all must return true for viewer to see the entity.
	CanSee []func(viewer *Player, target *Entity) bool
	// WorldPanic runs after a panic in a world's tick or message.
	WorldPanic []func(*World, any)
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
