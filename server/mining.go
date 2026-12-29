package server

import (
	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/protocol"
)

// Clients from 1.21 on do not work out Efficiency from the item: the server
// tells them player.mining_efficiency. Older ones read the enchantment.
const miningAttributeProtocol int32 = 767

// syncMining tells the client the Efficiency bonus of the held item whenever it
// changes, however it changed.
func (p *Player) syncMining() {
	if p.virtual || p.Protocol() < miningAttributeProtocol {
		return
	}
	var bonus float64
	if l := items.Level(p.inv.HeldItem(), "efficiency"); l > 0 {
		bonus = float64(l*l + 1)
	}
	if bonus == p.mining {
		return
	}
	p.mining = bonus
	p.Send(&protocol.EntityAttributes{EntityID: p.eid(), Attributes: []protocol.Attribute{
		{Key: "player.mining_efficiency", Value: bonus},
	}})
}

// instaBreaks is whether the client breaks the block as soon as it starts.
func (p *Player) instaBreaks(state uint16) bool {
	t := items.BreakTicks(state, p.inv.HeldItem())
	return t >= 0 && t <= 1
}
