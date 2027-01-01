// Package server owns sessions, worlds and entities.
//
// Concurrency: every World runs its own goroutine at 20 TPS and owns its
// blocks, entities and players. A coordinator goroutine handles joins and
// quits. They talk only through non-blocking messages. A player is owned by
// exactly one world at a time; reach it from elsewhere with Player.Do.
// Decoding and encoding happen on the network's group threads.
//
// The server never sends PlayerInfo, Teams or scoreboard packets: the UI layer
// owns them (and must list a player before its entity is spawned, e.g. from the
// Join and EnterWorld hooks).
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/world"
)

// Options configure a Server.
type Options struct {
	// HideSample keeps nicks out of the server list ping, which only gives the
	// count.
	HideSample bool
	// Advancements turns advancements on in every world (default off). See also
	// World.Advancements.
	Advancements bool
	// Hunger turns hunger on in every world (default off: the bar stays full,
	// nothing is spent and the server leaves eating to the game). See also
	// World.Hunger.
	Hunger bool
	// Redstone turns redstone on in every world (default off). See also
	// World.Redstone.
	Redstone     bool
	MaxPlayers   func() int // 0 (or nil) = unlimited
	ViewDistance int        // chunks, default 8
	IsOp         func(name string) bool
	// Refuse, if set, is why a networked player may not join ("" = may), such
	// as a ban. Any goroutine; it must not block.
	Refuse  func(name string) string
	Threads func() mcnet.ThreadStats // for snapshots
	Log     *slog.Logger
	// ReservedNames are refused to networked clients (case insensitive);
	// AddVirtualPlayer may use them.
	ReservedNames []string
	// IdleKick disconnects a networked player who does nothing for this long
	// (see Hooks.Activity and Player.SetIdleExempt); 0 never does.
	IdleKick time.Duration
	// PackTimeout is how long RequirePack waits for an answer; 0 is 2 minutes.
	PackTimeout time.Duration
	// Claim, if set, also reserves a networked nick outside this server, for
	// servers that players move between (see Player.MoveTo).
	Claim func(name string) (release func(), ok bool)
	// EntityIDs, if set, is shared by those servers: a player keeps its entity
	// ID when it moves.
	EntityIDs *atomic.Int32
	// Route, if set, is asked for each networked player before anything else
	// happens to it: another server (of those sharing Claim) takes the player
	// in place of this one, with that Passport. Any goroutine.
	Route func(*Player) (*Server, Passport)
}

// Server is one running game.
type Server struct {
	Hooks    Hooks
	Commands *Commands

	opt   Options
	log   *slog.Logger
	coord *actor
	ctime timers // coordinator timers

	online   atomic.Pointer[[]*Player] // immutable slice
	plugins  atomic.Pointer[[]PluginInfo]
	releases releaseCache
	eid      *atomic.Int32
	started  atomic.Bool

	ctx    context.Context
	cancel context.CancelFunc
	work   chan struct{} // bounds concurrent Async jobs
	queued atomic.Int32
	since  time.Time

	subMu sync.RWMutex
	subs  map[chan Event]struct{}

	mu       sync.Mutex
	stopping bool
	names    map[string]*Player // lowercase; nil while logging in
	joined   int                // networked players in names
	worlds   map[string]*World
	def      *World
}

// New creates a stopped server.
func New(opt Options) *Server {
	if opt.ViewDistance <= 0 {
		opt.ViewDistance = 8
	}
	if opt.MaxPlayers == nil {
		opt.MaxPlayers = func() int { return 0 }
	}
	if opt.Log == nil {
		opt.Log = slog.Default()
	}
	s := &Server{opt: opt, log: opt.Log, names: map[string]*Player{}, worlds: map[string]*World{},
		subs: map[chan Event]struct{}{}, eid: opt.EntityIDs, work: make(chan struct{}, 4*runtime.NumCPU()), since: time.Now()}
	if s.eid == nil {
		s.eid = &atomic.Int32{}
	}
	s.coord = newActor("coordinator", s.log)
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.Commands = newCommands(s)
	s.online.Store(&[]*Player{})
	s.Commands.registerPlugins()
	return s
}

// Log is the server logger.
func (s *Server) Log() *slog.Logger { return s.log }

// Context is cancelled when the server stops.
func (s *Server) Context() context.Context { return s.ctx }

// NewEntityID allocates an ID in the entity ID space, for entities a package
// manages with raw packets (holograms). Any goroutine.
func (s *Server) NewEntityID() int32 { return s.eid.Add(1) }

// NewWorld registers a world backed by blocks (which the server now owns).
// The first one is the default world. Names must be unique among live worlds.
// Any goroutine.
func (s *Server) NewWorld(name string, blocks *world.World) (*World, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !strings.Contains(name, ":") {
		name = "guilan:" + name
	}
	if s.stopping || s.worlds[name] != nil {
		return nil, fmt.Errorf("server: cannot create world %q", name)
	}
	blocks.Track()
	if s.opt.Redstone {
		blocks.TakeUpdates() // also what the game builds before the first tick
	}
	w := &World{Blocks: blocks, name: name, s: s, dayTime: Noon, players: map[int32]*Player{}, entities: map[int32]*Entity{}}
	w.actor = newActor(name, s.log)
	w.stats.Store(&WorldInfo{Name: name, TPS: TickRate})
	s.worlds[name] = w
	if s.def == nil {
		s.def = w
	}
	if s.started.Load() {
		w.start()
	}
	return w, nil
}

// DefaultWorld is where players join unless a PreJoin hook says otherwise.
func (s *Server) DefaultWorld() *World {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.def
}

// RemoveWorld sends its players to the default world and stops it. Safe from
// any goroutine. The default world cannot be removed.
func (s *Server) RemoveWorld(w *World) {
	def := s.DefaultWorld()
	if w == def {
		return
	}
	s.mu.Lock()
	if s.worlds[w.name] == w {
		delete(s.worlds, w.name)
	}
	s.mu.Unlock()
	w.actor.post(func() {
		w.closing = true
		for _, p := range w.Players() {
			p.Teleport(def, def.Blocks.Spawn)
		}
		w.flushMoves()
		tell(&s.Hooks.WorldRemoved, w, func(f func()) { w.actor.guard(f, w.panicked) })
		w.actor.stop()
	})
}

func (s *Server) worldList() []*World {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.SortedFunc(maps.Values(s.worlds), func(a, b *World) int { return strings.Compare(a.name, b.name) })
}

// Start launches the coordinator and world goroutines.
func (s *Server) Start() error {
	if s.DefaultWorld() == nil {
		return errors.New("server: no world")
	}
	if !s.started.CompareAndSwap(false, true) {
		return errors.New("server: already started")
	}
	s.coord.start(func() { s.ctime.tick(s.coord, nil) }, nil, nil)
	for _, w := range s.worldList() {
		w.start()
	}
	go s.watchdog()
	return nil
}

func (s *Server) watchdog() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-t.C:
		}
		actors := []*actor{s.coord}
		for _, w := range s.worldList() {
			actors = append(actors, w.actor)
		}
		for _, a := range actors {
			if since := a.busy.Load(); since != 0 && time.Since(time.Unix(0, since)) > 2*time.Second {
				s.log.Warn("tick stalled", "actor", a.name, "for", time.Since(time.Unix(0, since)))
			}
		}
	}
}

// Stop kicks everyone and stops all goroutines, waiting at most timeout.
func (s *Server) Stop(reason protocol.Text, timeout time.Duration) {
	s.mu.Lock()
	if s.stopping {
		s.mu.Unlock()
		return
	}
	s.stopping = true
	s.mu.Unlock()
	deadline := time.Now().Add(timeout)
	for _, p := range s.Players() {
		p.Kick(reason)
	}
	for len(s.Players()) > 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	s.cancel()
	var actors []*actor
	for _, w := range s.worldList() {
		actors = append(actors, w.actor)
	}
	actors = append(actors, s.coord)
	for _, a := range actors {
		a.stop()
	}
	for _, a := range actors {
		a.wait(time.Until(deadline) + 100*time.Millisecond)
	}
}

// Post runs fn on the coordinator goroutine.
func (s *Server) Post(fn func()) bool { return s.coord.post(fn) }

// After runs fn on the coordinator after ticks. Call it (and cancel) from the
// coordinator or before Start.
func (s *Server) After(ticks int, fn func()) (cancel func()) { return s.ctime.add(ticks, 0, fn) }

// Every is like After, repeating.
func (s *Server) Every(ticks int, fn func()) (cancel func()) {
	return s.ctime.add(ticks, ticks, fn)
}

// maxQueued bounds pending Async jobs.
const maxQueued = 1024

// Async runs slow work (database, Mojang, bcrypt, arena building) on the
// bounded worker pool. It returns false if the pool is saturated. Deliver
// results with Player.Do, World.Post or Server.Post.
func (s *Server) Async(work func(ctx context.Context)) bool {
	if s.queued.Add(1) > maxQueued {
		s.queued.Add(-1)
		return false
	}
	go func() {
		defer s.queued.Add(-1)
		select {
		case s.work <- struct{}{}:
		case <-s.ctx.Done():
			return
		}
		defer func() {
			<-s.work
			if r := recover(); r != nil {
				s.log.Error("panic in async job", "panic", r)
			}
		}()
		ctx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
		defer cancel()
		work(ctx)
	}()
	return true
}

// Players lists online players, virtual ones included. The slice is
// immutable; safe anywhere.
func (s *Server) Players() []*Player { return *s.online.Load() }

// Player finds an online player by name, case-insensitively.
func (s *Server) Player(name string) *Player {
	for _, p := range s.Players() {
		if strings.EqualFold(p.name, name) {
			return p
		}
	}
	return nil
}

// Broadcast sends a system chat message to everyone online.
func (s *Server) Broadcast(msg protocol.Text) {
	s.SendAll(&protocol.Chat{Message: msg, Position: 1})
}

// SendAll sends a packet to everyone online. Safe anywhere.
func (s *Server) SendAll(p protocol.Packet) {
	for _, pl := range s.Players() {
		pl.Send(p)
	}
}

// ---- mcnet.Backend ----

// Status implements mcnet.Backend.
func (s *Server) Status() mcnet.StatusInfo {
	var info mcnet.StatusInfo
	for _, p := range s.Players() {
		if p.virtual {
			continue
		}
		info.Online++
		if !s.opt.HideSample && len(info.Sample) < 12 {
			info.Sample = append(info.Sample, mcnet.Profile{Name: p.name, UUID: p.uuid})
		}
	}
	return info
}

// ReserveName implements mcnet.Backend. Options.ReservedNames are never available.
func (s *Server) ReserveName(name string) (func(), bool) {
	if slices.ContainsFunc(s.opt.ReservedNames, func(r string) bool { return strings.EqualFold(r, name) }) {
		return nil, false
	}
	release, ok := s.reserve(name)
	if !ok || s.opt.Claim == nil {
		return release, ok
	}
	unclaim, ok := s.opt.Claim(name)
	if !ok {
		release()
		return nil, false
	}
	return sync.OnceFunc(func() {
		release()
		unclaim()
	}), true
}

func (s *Server) reserve(name string) (func(), bool) {
	key := strings.ToLower(name)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, taken := s.names[key]; taken || s.stopping {
		return nil, false
	}
	s.names[key] = nil
	return sync.OnceFunc(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if p := s.names[key]; p != nil && !p.virtual {
			s.joined--
		}
		delete(s.names, key)
	}), true
}

// register records a player under its reserved name; s.mu must be held.
func (s *Server) register(p *Player) {
	s.names[strings.ToLower(p.name)] = p
	if !p.virtual {
		s.joined++
	}
}

// Join implements mcnet.Backend.
func (s *Server) Join(sess *mcnet.Session, prof mcnet.Profile, release func()) (mcnet.Receiver, error) {
	p := newPlayer(s, sess, prof, release)
	p.net, p.conn = sess, release
	if s.opt.Refuse != nil {
		if why := s.opt.Refuse(prof.Name); why != "" {
			return nil, mcnet.Kick(why)
		}
	}
	if s.opt.Route != nil {
		if to, pass := s.opt.Route(p); to != nil {
			// A server that cannot take them is as if there were none.
			if q := to.receive(sess, prof, release, pass); q != nil {
				s.forget(prof.Name)
				return q, nil
			}
		}
	}
	limit := s.opt.MaxPlayers()
	s.mu.Lock()
	switch {
	case s.stopping || !s.started.Load():
		s.mu.Unlock()
		return nil, mcnet.Kick("O servidor está reiniciando.")
	case limit > 0 && s.joined >= limit:
		s.mu.Unlock()
		return nil, mcnet.Kick("O servidor está cheio.")
	}
	s.register(p)
	s.mu.Unlock()
	if !s.coord.post(func() { s.join(p, nil) }) {
		return nil, mcnet.Kick("O servidor está reiniciando.")
	}
	return p, nil
}

// join runs on the coordinator. at overrides the placement of virtual players.
func (s *Server) join(p *Player, at *JoinEvent) {
	ev := at
	if ev == nil {
		ev = &JoinEvent{Player: p, World: s.DefaultWorld(), GameMode: protocol.Adventure}
		tell(&s.Hooks.PreJoin, ev, func(f func()) { s.coord.guard(f, nil) })
	}
	if ev.Location == (protocol.Location{}) {
		ev.Location = ev.World.Blocks.Spawn
	}
	p.gamemode.Store(int32(ev.GameMode))
	p.restrict(ev.Restricted, ev.Allowed)
	p.loc = ev.Location
	var worlds []string
	for _, w := range s.worldList() {
		worlds = append(worlds, w.name)
	}
	limit := s.opt.MaxPlayers()
	if limit <= 0 {
		limit = len(s.Players()) + 2
	}
	if p.adopted { // the client is already in the game: only the world changes
		p.Send(&protocol.UpdateViewDistance{Distance: int32(p.viewDist)})
	} else {
		p.Send(&protocol.JoinGame{EntityID: p.eid(), GameMode: ev.GameMode, Worlds: worlds, World: ev.World.name,
			MaxPlayers: int32(limit), ViewDistance: int32(s.opt.ViewDistance),
			OnlineMode: p.net != nil && p.net.Encrypted()})
		// The name on the client's F3 screen, as a length-prefixed string.
		p.Send(&protocol.PluginMessage{Channel: "minecraft:brand", Data: []byte("\x06guilan")})
		p.Send(&protocol.UpdateTags{})
	}
	p.Send(s.Commands.declaration(p))

	online := append(slices.Clone(s.Players()), p)
	s.online.Store(&online)
	s.log.Info("player joined", "name", p.name, "ip", p.IP(), "protocol", p.Protocol(), "virtual", p.virtual)
	s.Publish(Event{Kind: EventJoin, Player: p.name, UUID: p.uuid})
	tell(&s.Hooks.Join, p, func(f func()) { s.coord.guard(f, nil) })
	p.enter(ev.World, ev.Location, !p.adopted)
}

// quit runs on the coordinator after the player left its world.
func (s *Server) quit(p *Player) {
	online := slices.DeleteFunc(slices.Clone(s.Players()), func(o *Player) bool { return o == p })
	s.online.Store(&online)
	p.dropBossBars()
	tell(&s.Hooks.Quit, p, func(f func()) { s.coord.guard(f, nil) })
	s.Publish(Event{Kind: EventQuit, Player: p.name, UUID: p.uuid})
	p.release()
	s.log.Info("player left", "name", p.name)
}
