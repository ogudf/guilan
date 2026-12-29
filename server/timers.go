package server

import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

// Cooldown arms the cooldown key for ticks and reports true, unless it is
// still running. Cooldowns are per player and end with the connection.
func (p *Player) Cooldown(key string, ticks int) bool {
	if p.CooldownLeft(key) > 0 {
		return false
	}
	if p.cooldowns == nil {
		p.cooldowns = map[string]int{}
	}
	p.cooldowns[key] = p.ticks + ticks
	return true
}

// CooldownLeft is how many ticks of the cooldown remain.
func (p *Player) CooldownLeft(key string) int { return max(0, p.cooldowns[key]-p.ticks) }

// ResetCooldown ends a cooldown now.
func (p *Player) ResetCooldown(key string) { delete(p.cooldowns, key) }

// ItemCooldown greys out an item on the client for ticks.
func (p *Player) ItemCooldown(item string, ticks int) {
	p.Send(&protocol.SetCooldown{Item: mcdata.ItemID(item), Ticks: int32(ticks)})
}

// Notice sends a message unless one with the same key went out less than
// ticks ago.
func (p *Player) Notice(key string, ticks int, t protocol.Text) {
	if p.Cooldown("notice:"+key, ticks) {
		p.Message(t)
	}
}

// After runs fn after ticks if the player has stayed in this world all along.
func (p *Player) After(ticks int, fn func()) (cancel func()) {
	w, visit := p.Entity.world, p.visit
	return w.After(ticks, func() {
		if p.Entity.world == w && p.visit == visit && !p.gone.Load() {
			fn()
		}
	})
}
