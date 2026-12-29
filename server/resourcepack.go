package server

import (
	"sync/atomic"
	"time"

	"github.com/ogudf/guilan/protocol"
)

// defaultPackTimeout is how long a player has to answer the pack's screen.
const defaultPackTimeout = 2 * time.Minute

// packWait is a required pack of one player.
type packWait struct {
	id    protocol.UUID
	why   protocol.Text
	timer *time.Timer
}

type packState struct{ wait atomic.Pointer[packWait] }

// RequirePack sends a resource pack and kicks, with why, whoever declines it,
// fails to download it or does not answer in Options.PackTimeout. It works on
// every version: before 1.17 the client has no notion of a required pack, so
// only this kick enforces it. A new call replaces the previous pack. Any
// goroutine.
func (p *Player) RequirePack(pack protocol.ResourcePack, why protocol.Text) {
	if p.virtual || p.gone.Load() {
		return
	}
	pack.Required = true
	timeout := p.s.opt.PackTimeout
	if timeout <= 0 {
		timeout = defaultPackTimeout
	}
	w := &packWait{id: pack.ID, why: why}
	w.timer = time.AfterFunc(timeout, func() {
		if p.pack.wait.CompareAndSwap(w, nil) {
			p.Kick(why) // does nothing if the player went to another server
		}
	})
	if old := p.pack.wait.Swap(w); old != nil {
		old.timer.Stop()
	}
	p.Send(&pack)
}

// RemovePack stops requiring the pack and tells the client to drop it (1.20.3+;
// older ones keep it until another pack replaces it). Any goroutine.
func (p *Player) RemovePack(id protocol.UUID) {
	if old := p.pack.wait.Swap(nil); old != nil {
		old.timer.Stop()
	}
	p.Send(&protocol.ResourcePackRemove{ID: id})
}

// packStatus handles the client's answer.
func (p *Player) packStatus(v *protocol.ResourcePackStatus) {
	w := p.pack.wait.Load()
	// Answers name the pack from 1.20.3 (765) on.
	if w == nil || p.Protocol() >= 765 && v.ID != w.id {
		return
	}
	switch v.Status {
	case protocol.PackDeclined, protocol.PackFailed, protocol.PackBadURL, protocol.PackReloadFailed:
		w.timer.Stop()
		p.Kick(w.why)
	case protocol.PackAccepted, protocol.PackDownloaded, protocol.PackLoaded:
		// Answered; a failure may still follow.
		w.timer.Stop()
	}
}
