package server

import (
	"errors"
	"net/netip"
	"sync"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

// link is the connection behind a player: a network session or a virtual one.
type link interface {
	Send(protocol.Packet) bool
	Kick(protocol.Text)
	IP() netip.Addr
	Protocol() int32
}

type virtualLink struct {
	closed func()
	once   sync.Once
}

func (v *virtualLink) Send(protocol.Packet) bool { return true }
func (v *virtualLink) IP() netip.Addr            { return netip.Addr{} }
func (v *virtualLink) Protocol() int32           { return 0 }
func (v *virtualLink) Kick(protocol.Text)        { v.once.Do(v.closed) }

// AddVirtualPlayer creates a server controlled player in w. It behaves like a
// networked one (entity, visibility, events, combat) but receives no packets:
// drive it with Player.Input and watch it through Hooks. Remove it with Kick.
// Safe from any goroutine. The name may be one of
// Options.ReservedNames.
func (s *Server) AddVirtualPlayer(name string, props []protocol.Property, w *World, at protocol.Location, mode protocol.GameMode) (*Player, error) {
	if !mcnet.ValidName(name) {
		return nil, errors.New("server: invalid name")
	}
	release, ok := s.reserve(name)
	if !ok {
		return nil, errors.New("server: name in use")
	}
	v := &virtualLink{}
	p := newPlayer(s, v, mcnet.Profile{Name: name, UUID: protocol.OfflineUUID(name), Properties: props}, release)
	p.virtual = true
	v.closed = p.Closed
	s.mu.Lock()
	s.register(p)
	s.mu.Unlock()
	if !s.coord.post(func() {
		s.join(p, &JoinEvent{Player: p, World: w, Location: at, GameMode: mode})
	}) {
		release()
		return nil, errors.New("server: stopped")
	}
	return p, nil
}

// Virtual reports a server controlled player (any goroutine).
func (p *Player) Virtual() bool { return p.virtual }

// Input injects a serverbound packet (movement, attack, dig, use, chat...) as
// if a client had sent it; it goes through the same validation and hooks on
// the next tick. Call it from any goroutine; false if the queue is full.
func (p *Player) Input(pk protocol.Packet) bool { return p.Packet(pk) }
