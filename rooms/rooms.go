// Package rooms splits a game into many worlds of limited size that do not
// know about each other.
//
// Who arrives at the default world (an empty hall) is sent to the fullest room
// with a free place, and a new room is made when none has one. A room is
// removed the moment its last player leaves. Tab list, chat, join and leave
// messages and command suggestions never cross rooms, and /votekick moves a
// player to another room for good.
package rooms

import (
	"errors"
	"strconv"
	"strings"
	"sync"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

const (
	voteTime     = 30 * server.TickRate
	voteCooldown = 60 * server.TickRate
	minVoters    = 3 // players in a room for a vote to start
)

// Options describes the rooms of a game.
type Options struct {
	Capacity int // players per room
	// New creates the world of room id, never repeated, with a unique name.
	// Whatever it sets up on the world must go through World.Post: it runs
	// before anyone arrives. It is called with the manager locked.
	New func(id int) (*server.World, error)
	// Chat, if set, hears every line delivered in a room.
	Chat func(*server.ChatEvent)
}

type room struct {
	id, count int
	w         *server.World
	banned    map[string]bool // lower case nicks; guarded by Manager.mu

	// Owned by the world goroutine.
	vote  *vote
	asked map[string]int64 // nick -> when it may call a vote again
}

type vote struct {
	target   string
	yes      map[string]bool
	need     int
	finished func() // cancels the timeout
}

// Manager keeps the rooms of a server.
type Manager struct {
	s    *server.Server
	opt  Options
	hall *server.World

	mu    sync.Mutex
	next  int
	seats map[*server.Player]*room
	rooms map[*server.World]*room
}

// Attach makes the hall, which must be the first world of the server, and the
// hooks. Call it in Setup, before the game appends its own hooks, so that a
// player is listed before the game shows anything about them.
func Attach(s *server.Server, opt Options) (*Manager, error) {
	if opt.Capacity < 1 || opt.New == nil {
		return nil, errors.New("rooms: Capacity and New are required")
	}
	if s.DefaultWorld() != nil {
		return nil, errors.New("rooms: the hall must be the first world")
	}
	empty := world.New()
	empty.Spawn = protocol.At(0.5, 100, 0.5)
	hall, err := s.NewWorld("hall", empty)
	if err != nil {
		return nil, err
	}
	m := &Manager{s: s, opt: opt, hall: hall, seats: map[*server.Player]*room{}, rooms: map[*server.World]*room{}}
	h := &s.Hooks
	h.EnterWorld = append(h.EnterWorld, m.enter)
	h.LeaveWorld = append(h.LeaveWorld, m.leave)
	h.Quit = append(h.Quit, m.release)
	h.Chat = append(h.Chat, m.chat)
	h.SkinChanged = append(h.SkinChanged, m.skin)
	h.Move = append(h.Move, func(e *server.MoveEvent) {
		if e.Player.World() == hall { // nobody falls while waiting
			e.Cancelled = true
		}
	})
	h.CanSee = append(h.CanSee, func(v *server.Player, e *server.Entity) bool {
		return e.Player() == nil || v.World() != hall
	})
	h.Listed = append(h.Listed, m.Together)
	s.Commands.Register(server.Command{Name: "votekick", Help: "/votekick <nick> - vota para tirar alguém deste mundo", Run: m.call,
		Complete: func(c *server.CommandContext) []string {
			var nicks []string
			if c.Player != nil {
				for _, o := range s.Players() {
					if m.Together(c.Player, o) {
						nicks = append(nicks, o.Name())
					}
				}
			}
			return nicks
		}})
	s.Commands.Register(server.Command{Name: "sim", Help: "Vota a favor do votekick", Run: m.yes})
	return m, nil
}

// Contains reports whether w is one of the rooms (not the hall, nor any other
// world of the server).
func (m *Manager) Contains(w *server.World) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rooms[w] != nil
}

// Together reports whether two players are in the same room.
func (m *Manager) Together(a, b *server.Player) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.seats[a] != nil && m.seats[a] == m.seats[b]
}

// Count is the number of rooms.
func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.rooms)
}

// pick seats p in the fullest room that takes them; the oldest on a tie. The
// manager must be locked.
func (m *Manager) pick(p *server.Player) (*room, error) {
	nick := strings.ToLower(p.Name())
	var best *room
	for _, r := range m.rooms {
		if r.count >= m.opt.Capacity || r.banned[nick] {
			continue
		}
		if best == nil || r.count > best.count || r.count == best.count && r.id < best.id {
			best = r
		}
	}
	if best == nil {
		m.next++
		w, err := m.opt.New(m.next)
		if err != nil {
			return nil, err
		}
		best = &room{id: m.next, w: w, banned: map[string]bool{}, asked: map[string]int64{}}
		m.rooms[w] = best
	}
	best.count++
	m.seats[p] = best
	return best, nil
}

// release frees the seat of p, removing the room if it was the last one.
func (m *Manager) release(p *server.Player) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unseat(p)
}

func (m *Manager) unseat(p *server.Player) {
	r := m.seats[p]
	if r == nil {
		return
	}
	delete(m.seats, p)
	if r.count--; r.count == 0 {
		delete(m.rooms, r.w)
		m.s.RemoveWorld(r.w)
	}
}

func (m *Manager) of(w *server.World) *room {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rooms[w]
}

func (m *Manager) send(p *server.Player) {
	m.mu.Lock()
	r := m.seats[p]
	var err error
	if r == nil {
		r, err = m.pick(p)
	}
	m.mu.Unlock()
	if err != nil {
		m.s.Log().Error("rooms: cannot create a room", "err", err)
		p.Kick(protocol.C("red", "Não foi possível abrir um mundo. Tente de novo."))
		return
	}
	p.Teleport(r.w, r.w.Blocks.Spawn)
}

func entry(p *server.Player) protocol.PlayerInfoEntry {
	return protocol.PlayerInfoEntry{UUID: p.ID(), Name: p.Name(), Properties: p.Properties(), GameMode: p.GameMode()}
}

func list(entries ...protocol.PlayerInfoEntry) *protocol.PlayerInfo {
	return &protocol.PlayerInfo{Action: protocol.InfoAdd, Entries: entries}
}

func unlist(ids ...protocol.UUID) *protocol.PlayerInfo {
	info := &protocol.PlayerInfo{Action: protocol.InfoRemove}
	for _, id := range ids {
		info.Entries = append(info.Entries, protocol.PlayerInfoEntry{UUID: id})
	}
	return info
}

func notice(w *server.World, color, sign, nick, text string) {
	t := protocol.C(color, sign)
	t.Extra = []protocol.Text{protocol.C("white", nick), protocol.C("gray", text)}
	w.Message(t)
}

func (m *Manager) enter(p *server.Player, w *server.World) {
	if w == m.hall {
		m.send(p)
		return
	}
	if m.of(w) == nil {
		return
	}
	for _, o := range w.Players() {
		p.Send(list(entry(o)))
		if o != p {
			o.Send(list(entry(p)))
		}
	}
	notice(w, "green", "[+] ", p.Name(), " entrou no mundo.")
}

func (m *Manager) leave(p *server.Player, w *server.World) {
	// A seat is only freed after this, so the room is still known.
	if m.of(w) == nil {
		return
	}
	var ids []protocol.UUID
	for _, o := range w.Players() {
		ids = append(ids, o.ID())
		if o != p {
			o.Send(unlist(p.ID()))
		}
	}
	p.Send(unlist(ids...))
	notice(w, "red", "[-] ", p.Name(), " saiu do mundo.")
}

func (m *Manager) skin(p *server.Player) {
	w := p.World()
	if w == nil || m.of(w) == nil {
		return
	}
	for _, o := range w.Players() {
		o.Send(unlist(p.ID()))
		o.Send(list(entry(p)))
	}
}

func (m *Manager) chat(e *server.ChatEvent) {
	w := e.Player.World()
	if e.Cancelled || w == nil || m.of(w) == nil && w != m.hall {
		return
	}
	if m.opt.Chat != nil && w != m.hall {
		m.opt.Chat(e)
	}
	e.Cancelled = true // the server would send it to every room
	if w == m.hall {
		return
	}
	m.s.Log().Info("chat", "name", e.Player.Name(), "world", w.Name(), "message", e.Message)
	m.s.Publish(server.Event{Kind: server.EventChat, Channel: "room", Player: e.Player.Name(), UUID: e.Player.ID(),
		World: w.Name(), Message: e.Message})
	// A system message: every client version takes it.
	w.Message(protocol.T("<" + e.Player.Name() + "> " + e.Message))
}

// call starts a vote. Commands run on the goroutine of the sender's world,
// which is the only one that touches the vote of a room.
func (m *Manager) call(c *server.CommandContext) {
	p := c.Player
	if p == nil {
		c.Reply(protocol.T("Só jogadores."))
		return
	}
	w := p.World()
	r := m.of(w)
	red := func(s string) { p.Message(protocol.C("red", s)) }
	if r == nil {
		return
	}
	if len(c.Args) == 0 {
		red("Use /votekick <nick>.")
		return
	}
	var target *server.Player
	for _, o := range w.Players() {
		if strings.EqualFold(o.Name(), c.Args[0]) {
			target = o
		}
	}
	nick := strings.ToLower(p.Name())
	switch n := len(w.Players()); {
	case target == nil:
		red("Ninguém com esse nick neste mundo.")
	case target == p:
		red("Você não pode votar contra si mesmo.")
	case n < minVoters:
		red("Precisa de pelo menos 3 jogadores no mundo.")
	case r.vote != nil:
		red("Já há uma votação em andamento.")
	case w.Age() < r.asked[nick]:
		red("Espere um pouco para abrir outra votação.")
	default:
		r.asked[nick] = w.Age() + voteCooldown
		// Most of the others, never one alone.
		v := &vote{target: target.Name(), yes: map[string]bool{nick: true}, need: max(2, (n-1)/2+1)}
		r.vote = v
		v.finished = w.After(voteTime, func() {
			r.vote = nil
			w.Message(protocol.C("gray", "Votação contra "+v.target+" encerrada: não passou."))
		})
		w.Message(protocol.C("gold", p.Name()+" quer tirar "+v.target+" deste mundo. Digite /sim em 30 s. Votos: "+count(v)))
	}
}

func count(v *vote) string { return strconv.Itoa(len(v.yes)) + "/" + strconv.Itoa(v.need) }

func (m *Manager) yes(c *server.CommandContext) {
	p := c.Player
	if p == nil {
		return
	}
	w := p.World()
	r := m.of(w)
	if r == nil || r.vote == nil {
		p.Message(protocol.C("red", "Não há votação agora."))
		return
	}
	v, nick := r.vote, strings.ToLower(p.Name())
	switch {
	case strings.EqualFold(p.Name(), v.target):
		p.Message(protocol.C("red", "Esta votação é sobre você."))
		return
	case v.yes[nick]:
		p.Message(protocol.C("red", "Você já votou."))
		return
	}
	v.yes[nick] = true
	w.Message(protocol.C("gold", p.Name()+" votou contra "+v.target+": "+count(v)))
	if len(v.yes) < v.need {
		return
	}
	v.finished()
	r.vote = nil
	w.Message(protocol.C("red", v.target+" foi retirado deste mundo por votação."))
	// Banned even if they left meanwhile.
	m.mu.Lock()
	r.banned[strings.ToLower(v.target)] = true
	m.mu.Unlock()
	for _, o := range w.Players() {
		if strings.EqualFold(o.Name(), v.target) {
			o.Message(protocol.C("red", "Você foi retirado do mundo por votação e não volta a ele."))
			m.mu.Lock()
			m.unseat(o)
			m.mu.Unlock()
			m.send(o)
		}
	}
}
