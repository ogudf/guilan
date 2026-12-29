package server

import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

const (
	// textDisplayProtocol is 1.19.4, the first version with text displays.
	textDisplayProtocol = 762
	// A name tag hangs above a marker stand; a text display grows upwards from
	// its own position. This lines the two up.
	textDisplayLift = 0.25
)

var textDisplayType = mcdata.EntityID("text_display")

// asDisplay reports whether p is shown e as a text display.
func (p *Player) asDisplay(e *Entity) bool {
	return e.hologram && p.Protocol() >= textDisplayProtocol
}

func lifted(l protocol.Location) protocol.Location {
	l.Y += textDisplayLift
	return l
}

// metadataOf is e as p's client gets it. Health is private: every other entity
// reports full health and no absorption. Zero stays, as it plays the death.
func (p *Player) metadataOf(e *Entity) *protocol.EntityMetadata {
	if p.asDisplay(e) {
		return &protocol.EntityMetadata{EntityID: e.id, Kind: protocol.KindTextDisplay,
			Meta: protocol.Metadata{CustomName: e.meta.CustomName, NoGravity: true}}
	}
	m := e.meta
	if e != p.Entity {
		if full := e.MaxHealth(); m.Health > 0 && full > 0 {
			m.Health = full
		}
		m.Absorption = 0
	}
	return &protocol.EntityMetadata{EntityID: e.id, Kind: e.Kind, Meta: m}
}

func (w *World) sendMetadata(e *Entity) {
	for _, p := range w.players {
		if p.Sees(e) {
			p.Send(p.metadataOf(e))
		}
	}
}

func (w *World) sendTeleport(e *Entity, to protocol.Location, onGround bool) {
	for _, p := range w.players {
		if !p.Sees(e) {
			continue
		}
		at := to
		if p.asDisplay(e) {
			at = lifted(to)
		}
		p.Send(&protocol.EntityTeleport{EntityID: e.id, Loc: at, OnGround: onGround})
	}
}
