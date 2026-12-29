package server

import (
	"slices"

	"github.com/ogudf/guilan/protocol"
)

// mannequinListed is how long a mannequin stays in the player list: clients
// load the skin from there.
const mannequinListed = 3 * TickRate

type mannequin struct {
	name  string // above the head, at most 16 characters
	props []protocol.Property
}

// NewMannequin is a still figure that looks like a player wearing the skin of
// props (see auth.Mojang.Textures; nil is a default skin). It is not a player:
// no events, not counted online. It works in every version.
func NewMannequin(loc protocol.Location, name string, props []protocol.Property) *Entity {
	e := NewEntity("mannequin", loc)
	e.Kind = protocol.KindPlayer
	e.meta = protocol.Metadata{Health: 20, SkinParts: 0x7f, NoGravity: true}
	e.mannequin = &mannequin{name, slices.Clone(props)}
	return e
}

// showMannequin spawns e on p's client, listing it just long enough.
func (p *Player) showMannequin(e *Entity) {
	m, loc, w := e.mannequin, e.sent, e.world
	p.Send(&protocol.PlayerInfo{Action: protocol.InfoAdd, Entries: []protocol.PlayerInfoEntry{{
		UUID: e.uuid, Name: m.name, Properties: m.props, GameMode: protocol.Survival}}})
	p.Send(&protocol.SpawnPlayer{EntityID: e.id, UUID: e.uuid, Loc: loc})
	p.Send(p.metadataOf(e))
	p.Send(&protocol.EntityHeadLook{EntityID: e.id, Yaw: loc.Yaw})
	if eq := e.equipmentPacket(true); len(eq.Items) > 0 {
		p.Send(eq)
	}
	w.After(mannequinListed, func() {
		p.Send(&protocol.PlayerInfo{Action: protocol.InfoRemove, Entries: []protocol.PlayerInfoEntry{{UUID: e.uuid}}})
	})
}
