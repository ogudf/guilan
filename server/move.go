package server

import (
	"errors"
	"slices"
	"strings"
	"sync"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

// Players move between servers of one process without reconnecting: the
// server moved out of sees a quit, the other one a join, and the client only a
// world change. The servers share Options.Claim and Options.EntityIDs.

// Passport is what a player takes along from server to server.
type Passport struct {
	Home   string // who sent the player away through Options.Route
	Verify bool   // still to pass a check Home asked for
	Walked bool   // has moved around, for chat protections
}

// Passport of the player. Change it only on the goroutine that owns the player.
func (p *Player) Passport() *Passport { return &p.passport }

// receive is Join for a player another server's Route sent here; nil if it
// cannot be taken. The name stays held by release.
func (s *Server) receive(sess *mcnet.Session, prof mcnet.Profile, release func(), pass Passport) *Player {
	p := newPlayer(s, sess, prof, nil)
	p.net, p.conn, p.passport = sess, release, pass
	p.release = sync.OnceFunc(func() {
		s.free(p)
		release()
	})
	limit := s.opt.MaxPlayers()
	s.mu.Lock()
	_, taken := s.names[strings.ToLower(p.name)]
	if taken || s.stopping || !s.started.Load() || limit > 0 && s.joined >= limit {
		s.mu.Unlock()
		return nil
	}
	s.register(p)
	s.mu.Unlock()
	if !s.coord.post(func() { s.join(p, nil) }) {
		s.free(p)
		return nil
	}
	return p
}

// forget drops a name reserved for a player that another server took.
func (s *Server) forget(name string) {
	key := strings.ToLower(name)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.names[key] == nil {
		delete(s.names, key)
	}
}

// MoveTo takes the player to the server "to", right after the running handler
// returns. Call it on the goroutine of the player's world. The error is ready to
// be shown.
func (p *Player) MoveTo(to *Server) error {
	from, cur := p.s, p.Entity.world
	switch {
	case cur == nil || p.net == nil || p.gone.Load():
		return errors.New("Agora não dá para trocar de servidor.")
	case to == from:
		return errors.New("Você já está aqui.")
	case p.restricted:
		return errors.New("Entre na conta primeiro.")
	}
	if to.opt.Refuse != nil {
		if why := to.opt.Refuse(p.name); why != "" {
			return errors.New(why)
		}
	}
	limit := to.opt.MaxPlayers()
	key := strings.ToLower(p.name)
	to.mu.Lock()
	defer to.mu.Unlock()
	switch _, taken := to.names[key]; {
	case to.stopping || !to.started.Load():
		return errors.New("Esse servidor está fora do ar. Tente daqui a pouco.")
	case taken:
		return errors.New("Já existe um jogador lá com esse nome.")
	case limit > 0 && to.joined >= limit:
		return errors.New("Esse servidor está cheio.")
	}
	to.names[key] = nil // held until adopt
	cancel := func() {
		to.mu.Lock()
		defer to.mu.Unlock()
		if to.names[key] == nil {
			delete(to.names, key)
		}
	}
	if !cur.actor.post(func() { p.leaveFor(to, cur, cancel) }) {
		delete(to.names, key)
		return errors.New("Agora não dá para trocar de servidor.")
	}
	return nil
}

// leaveFor runs on the player's world.
func (p *Player) leaveFor(to *Server, w *World, cancel func()) {
	if p.World() != w || p.gone.Load() || p.closed.Load() {
		cancel()
		return
	}
	p.detach()
	w.remove(p)
	w.moves = slices.DeleteFunc(w.moves, func(m move) bool { return m.p == p })
	p.setOwner(nil)
	if !p.s.coord.post(func() { p.s.hand(p, to, cancel) }) {
		cancel()
		p.sess.Kick(protocol.T("O servidor está reiniciando."))
		p.release()
	}
}

// free drops the name of p, which left without disconnecting.
func (s *Server) free(p *Player) {
	key := strings.ToLower(p.name)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.names[key] == p {
		delete(s.names, key)
		s.joined--
	}
}

// hand is quit for a player that goes on to another server. Coordinator.
func (s *Server) hand(p *Player, to *Server, cancel func()) {
	online := slices.DeleteFunc(slices.Clone(s.Players()), func(o *Player) bool { return o == p })
	s.online.Store(&online)
	p.dropBossBars()
	for _, h := range s.Hooks.Quit {
		s.coord.guard(func() { h(p) }, nil)
	}
	s.Publish(Event{Kind: EventQuit, Player: p.name, UUID: p.uuid})
	s.free(p)
	p.resetClient()
	p.gone.Store(true)
	s.log.Info("player moved away", "name", p.name)
	to.adopt(p)
}

// resetClient removes from the client what would outlive the world change.
func (p *Player) resetClient() {
	info := &protocol.PlayerInfo{Action: protocol.InfoRemove}
	p.listed.Range(func(id, _ any) bool {
		info.Entries = append(info.Entries, protocol.PlayerInfoEntry{UUID: id.(protocol.UUID)})
		return true
	})
	if len(info.Entries) > 0 {
		p.Send(info)
	}
	p.teams.Range(func(name, _ any) bool {
		p.Send(&protocol.Teams{Name: name.(string), Mode: 1})
		return true
	})
	p.boards.Range(func(name, _ any) bool {
		p.Send(&protocol.ScoreboardObjective{Name: name.(string), Mode: 1})
		return true
	})
	p.ClearEffects()
	p.Send(&protocol.CloseWindow{})
	p.Send(&protocol.SetExperience{})
	p.Send(&protocol.ClearTitles{Reset: true})
	p.Send(&protocol.ActionBar{})
	p.Send(&protocol.TabHeader{})
}

// adopt makes the player of s for the connection of old.
func (s *Server) adopt(old *Player) {
	p := newPlayer(s, old.sess, mcnet.Profile{Name: old.name, UUID: old.uuid, Properties: old.Properties(), Online: old.online}, nil)
	p.net, p.conn, p.adopted = old.net, old.conn, true
	p.passport = old.passport
	p.Entity.id = old.eid()
	p.meta.SkinParts, p.meta.LeftHanded = old.meta.SkinParts, old.meta.LeftHanded
	p.settings, p.viewDist = old.settings, min(old.viewDist, s.opt.ViewDistance)
	p.teleportID = old.teleportID
	p.ping.Store(old.ping.Load())
	p.isolated.Store(old.isolated.Load())
	p.stale = true // forces the client to load the new world from scratch
	conn := p.conn
	p.release = sync.OnceFunc(func() {
		s.free(p)
		if conn != nil {
			conn()
		}
	})
	s.mu.Lock()
	s.register(p)
	s.mu.Unlock()
	p.net.Rebind(p)
	select {
	case <-p.net.Done():
		p.Closed()
	default:
	}
	if !s.coord.post(func() { s.join(p, nil) }) {
		p.Kick(protocol.T("O servidor está reiniciando."))
		p.release()
	}
}

// track follows what the client has of a kind with a mode: 0 creates, 1 removes.
func track(m *sync.Map, name string, mode int8) {
	switch mode {
	case 0:
		m.Store(name, true)
	case 1:
		m.Delete(name)
	}
}
