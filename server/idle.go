package server

import (
	"fmt"
	"time"

	"github.com/ogudf/guilan/protocol"
)

// SetIdleExempt gives (true) or takes away the protection against
// Options.IdleKick. It lasts while the player is connected and is not saved.
// Any goroutine.
func (p *Player) SetIdleExempt(exempt bool) { p.idleExempt.Store(exempt) }

// IdleExempt reports SetIdleExempt. Any goroutine.
func (p *Player) IdleExempt() bool { return p.idleExempt.Load() }

// noteActivity runs before the packet is handled, while the player is still
// where it was.
func (p *Player) noteActivity(pk protocol.Packet) {
	if !p.active(pk) {
		return
	}
	p.activeAt = p.ticks
	for _, h := range p.s.Hooks.Activity {
		h(p)
	}
}

func (p *Player) active(pk protocol.Packet) bool {
	switch v := pk.(type) {
	case *protocol.PlayerMove:
		return v.HasPos && v.Pos != p.loc.Vec3 || v.HasRot && (v.Yaw != p.loc.Yaw || v.Pitch != p.loc.Pitch)
	case *protocol.ChatMessage, *protocol.EntityAction, *protocol.ArmSwing, *protocol.UseEntity,
		*protocol.PlayerDig, *protocol.PlayerPlace, *protocol.UseItem, *protocol.HeldSlot,
		*protocol.ClickWindow, *protocol.ClosedWindow, *protocol.CreativeSlot:
		return true
	}
	return false
}

// kickIdle runs each tick. Players still logging in have their own time limit.
func (p *Player) kickIdle() {
	limit := p.s.opt.IdleKick
	if limit <= 0 || p.virtual || p.restricted || p.IdleExempt() {
		return
	}
	if time.Duration(p.ticks-p.activeAt)*tickTime > limit {
		p.Kick(protocol.C("red", fmt.Sprintf("Você ficou mais de %d minutos sem atividade.", int(limit.Minutes()))))
	}
}
