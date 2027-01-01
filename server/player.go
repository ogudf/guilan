package server

import (
	"context"
	"sync"
	"sync/atomic"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// inboxSize bounds the commands waiting for the world, per player.
const inboxSize = 128

// Player is an online player. Methods marked "any goroutine" are thread-safe;
// all others (including the embedded Entity) belong to the goroutine of the
// player's current world. From elsewhere use Do.
type Player struct {
	*Entity

	// immutable or thread-safe
	s        *Server
	sess     link
	net      *mcnet.Session // nil for virtual players
	pack     packState
	name     string
	online   bool
	virtual  bool
	release  func()
	conn     func() // releases what the connection reserved on arrival
	adopted  bool   // moved in from another server
	passport Passport
	gone     atomic.Bool // moved out: this Player is dead
	teams    sync.Map    // name: the teams the client has
	boards   sync.Map    // name: the scoreboard objectives the client has
	inbox    chan protocol.Packet
	dy       float64 // vertical blocks/tick of the last move
	stride   float64 // horizontal blocks of the last move
	strideAt int     // ticks at that move
	swungAt  int     // ticks at the last swing; the attack recharges from it
	closed   atomic.Bool
	isolated atomic.Bool
	gamemode atomic.Int32
	ping     atomic.Int32
	props    atomic.Pointer[[]protocol.Property]
	values   sync.Map
	listed   sync.Map // protocol.UUID: who is in the client's player list
	bossBars sync.Map // *BossBar: the bars the client shows

	mu    sync.Mutex
	owner *World
	// Do calls made before the first world, run on arrival.
	entered bool
	pending []func()
	info    map[string]string

	// world owned
	viewing     map[int32]*Entity
	waypoints   map[int32]protocol.Waypoint // locator bar dots on the client, by entity ID
	chunks      map[world.ChunkPos]bool
	center      world.ChunkPos
	viewDist    int
	inv         Inventory
	health      float32
	food        int32
	hunger      hungerState
	xp          int // total experience points
	effects     map[int8]*effect
	healthBoost float32
	mining      float64 // efficiency bonus the client was last told
	allowFly    bool
	flying      bool
	restricted  bool
	allowed     map[string]bool
	anchor      protocol.Location // restricted position

	teleportID      int32
	pendingTeleport int32
	teleportAge     int

	sneaking, sprinting bool
	using               bool
	useTicks            int
	moved, settings     bool

	blockUse  blockUse
	cooldowns map[string]int // key: tick it ends
	fakes     map[protocol.BlockPos]uint16
	dug       []dugBlock // see unstick
	visit     int        // worlds left, to drop timers of an earlier stay

	stale        bool // was in a manual world
	ticks        int
	activeAt     int // ticks at the last activity
	idleExempt   atomic.Bool
	keepAliveID  int64
	keepAliveAge int // ticks waiting for the answer, 0 none

	adv advancementState // owned by the world goroutine
}

type blockUse struct {
	at   int
	hand protocol.Hand
	set  bool
}

type effect struct {
	amplifier int8
	ticks     int32
	flags     int8
	age       int32 // ticks active
	flagged   bool  // the effect set the entity flag, and clears it
}

func newPlayer(s *Server, sess link, prof mcnet.Profile, release func()) *Player {
	p := &Player{
		s: s, sess: sess, name: prof.Name, online: prof.Online, release: release,
		inbox:   make(chan protocol.Packet, inboxSize),
		viewing: map[int32]*Entity{}, chunks: map[world.ChunkPos]bool{}, viewDist: s.opt.ViewDistance,
		health: 20, food: maxFood, hunger: hungerState{saturation: spawnSaturation}, effects: map[int8]*effect{},
	}
	p.Entity = &Entity{id: s.eid.Add(1), uuid: prof.UUID, Type: playerType, Kind: protocol.KindPlayer, player: p,
		meta: protocol.Metadata{Health: 20, SkinParts: 0x7f}}
	p.props.Store(&prof.Properties)
	p.inv.p = p
	return p
}

func (p *Player) eid() int32 { return p.Entity.id }

// ID is the account UUID (any goroutine). The entity ID is EntityID.
func (p *Player) ID() protocol.UUID { return p.uuid }

// Name of the player (any goroutine).
func (p *Player) Name() string { return p.name }

// IP address, "" for virtual players (any goroutine).
func (p *Player) IP() string {
	if p.virtual {
		return ""
	}
	return p.sess.IP().String()
}

// Resumed reports a player that another server handed over, already logged
// in (any goroutine).
func (p *Player) Resumed() bool { return p.adopted || p.net != nil && p.net.Resumed() }

// Moved reports a player that came from another server of this process (any
// goroutine).
func (p *Player) Moved() bool { return p.adopted }

// Reconnect makes the client connect again to the address it used, showing
// kick if it does not leave. False, doing nothing, for clients older than
// 1.20.5 and virtual players. Any goroutine.
func (p *Player) Reconnect(kick protocol.Text) bool { return p.net != nil && p.net.Transfer(kick) }

// Redirect is Reconnect to another port of the same host. Any goroutine.
func (p *Player) Redirect(port uint16, kick protocol.Text) bool {
	return p.net != nil && p.net.TransferPort(port, kick)
}

// CanTransfer reports a client that can be told to connect elsewhere (1.20.5
// or newer). Any goroutine.
func (p *Player) CanTransfer() bool {
	if p.net == nil || p.net.Protocol() < 766 {
		return false
	}
	host, _ := p.net.Address()
	return host != ""
}

// RedirectTo is Redirect to another host too; "" is the one the client used.
// Any goroutine.
func (p *Player) RedirectTo(host string, port uint16, kick protocol.Text) bool {
	return p.net != nil && !p.gone.Load() && p.net.TransferTo(host, port, kick)
}

// Address is the host and port the client typed to connect, "" and 0 for
// virtual players. Any goroutine.
func (p *Player) Address() (host string, port uint16) {
	if p.net == nil {
		return "", 0
	}
	return p.net.Address()
}

// Online reports a Mojang verified account (any goroutine).
func (p *Player) Online() bool { return p.online }

// Protocol version of the client, 0 for virtual players (any goroutine).
func (p *Player) Protocol() int32 { return p.sess.Protocol() }

// Server of the player (any goroutine).
func (p *Player) Server() *Server { return p.s }

// Op reports operator rights (any goroutine).
func (p *Player) Op() bool { return !p.virtual && p.s.opt.IsOp != nil && p.s.opt.IsOp(p.name) }

// Ping in milliseconds (any goroutine).
func (p *Player) Ping() int { return int(p.ping.Load()) }

// GameMode (any goroutine).
func (p *Player) GameMode() protocol.GameMode { return protocol.GameMode(p.gamemode.Load()) }

// Penalize counts abuse (command spam, cheating); enough of it isolates the
// connection on a low priority thread (any goroutine).
func (p *Player) Penalize(points int) {
	if p.net != nil {
		p.net.Penalize(points)
	}
}

// Value returns data stored with SetValue (any goroutine).
func (p *Player) Value(key any) any { v, _ := p.values.Load(key); return v }

// SetValue keeps per player data for other packages (any goroutine).
func (p *Player) SetValue(key, value any) { p.values.Store(key, value) }

// SetInfo attaches a label shown in snapshots (any goroutine).
func (p *Player) SetInfo(key, value string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.info == nil {
		p.info = map[string]string{}
	}
	p.info[key] = value
}

// World that owns the player now, nil before the first one and once gone (any
// goroutine).
func (p *Player) World() *World {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.owner
}

func (p *Player) setOwner(w *World) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.owner = w
}

// Do runs fn on the goroutine of the world that owns the player, following it
// across world changes. Before the first world (Hooks.PreJoin and Join) it is
// held until the player arrives. It is dropped if the player left (any
// goroutine).
func (p *Player) Do(fn func()) {
	p.mu.Lock()
	defer p.mu.Unlock() // held while posting so it orders after a transfer
	if !p.entered {
		p.pending = append(p.pending, fn)
		return
	}
	if p.owner != nil {
		p.post(p.owner, fn)
	}
}

// post queues fn on w. p.mu is held.
func (p *Player) post(w *World, fn func()) {
	w.actor.post(func() {
		if p.World() != w {
			p.Do(fn)
			return
		}
		fn()
	})
}

// Async runs work on the worker pool and then the returned function (if any)
// on the player's world (any goroutine).
func (p *Player) Async(work func(ctx context.Context) (then func())) bool {
	return p.s.Async(func(ctx context.Context) {
		if then := work(ctx); then != nil {
			p.Do(then)
		}
	})
}

// enter hands the player to w. The caller must be the current owner (or the
// coordinator during join) and must not touch the player afterwards.
func (p *Player) enter(w *World, loc protocol.Location, join bool) {
	def := p.s.DefaultWorld()
	p.mu.Lock()
	defer p.mu.Unlock()
	p.owner = w
	if !w.actor.post(func() { w.arrive(p, loc, join) }) {
		p.owner = def // the target was removed meanwhile
		def.actor.post(func() { def.arrive(p, def.Blocks.Spawn, join) })
	}
	if !p.entered {
		p.entered = true
		for _, fn := range p.pending { // queued after the arrival
			p.post(p.owner, fn)
		}
		p.pending = nil
	}
}

// Send queues a packet; never blocks (any goroutine).
func (p *Player) Send(pk protocol.Packet) {
	if p.gone.Load() {
		return
	}
	switch v := pk.(type) {
	case *protocol.Teams:
		track(&p.teams, v.Name, v.Mode)
	case *protocol.ScoreboardObjective:
		track(&p.boards, v.Name, v.Mode)
	}
	if info, ok := pk.(*protocol.PlayerInfo); ok {
		p.trackList(info)
	}
	if chat, ok := pk.(*protocol.Chat); ok {
		c := *chat // the packet may be shared between players
		c.Message = protocol.Linkify(c.Message)
		pk = &c
	}
	p.sess.Send(pk)
}

// Message sends a system chat message (any goroutine).
func (p *Player) Message(t protocol.Text) { p.Send(&protocol.Chat{Message: t, Position: 1}) }

// ActionBar shows text above the hotbar (any goroutine).
func (p *Player) ActionBar(t protocol.Text) { p.Send(&protocol.ActionBar{Message: t}) }

// Title shows a title and subtitle with times in ticks (any goroutine).
func (p *Player) Title(title, sub protocol.Text, fadeIn, stay, fadeOut int32) {
	p.Send(&protocol.TitleTimes{FadeIn: fadeIn, Stay: stay, FadeOut: fadeOut})
	p.Send(&protocol.Subtitle{Text: sub})
	p.Send(&protocol.Title{Text: title})
}

// PlaySound plays a sound only this player hears, at pos (any goroutine).
func (p *Player) PlaySound(name string, pos protocol.Vec3, volume, pitch float32) {
	p.Send(&protocol.Sound{Name: name, Category: protocol.SoundPlayers, Pos: pos, Volume: volume, Pitch: pitch})
}

// Kick disconnects with a reason (any goroutine).
func (p *Player) Kick(reason protocol.Text) {
	if !p.gone.Load() {
		p.sess.Kick(reason)
	}
}

// Filter implements mcnet.Receiver.
func (p *Player) Filter(pk protocol.Packet) bool {
	return p.s.Hooks.Inbound.Run(func(h func(*Player, protocol.Packet) bool) bool { return h(p, pk) })
}

// Packet implements mcnet.Receiver; false when the queue is full.
func (p *Player) Packet(pk protocol.Packet) bool {
	select {
	case p.inbox <- pk:
		return true
	default:
		return false
	}
}

// SetIsolated implements mcnet.Receiver.
func (p *Player) SetIsolated(v bool) { p.isolated.Store(v) }

// Closed implements mcnet.Receiver; the owning world notices on its tick.
func (p *Player) Closed() { p.closed.Store(true) }

// Properties are the signed profile properties (skin) (any goroutine).
func (p *Player) Properties() []protocol.Property { return *p.props.Load() }
