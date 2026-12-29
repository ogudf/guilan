package guilan

import (
	"context"
	"net"
	"net/netip"
	"strconv"
	"time"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// drainPace spaces the transfers, so the replacement is not flooded.
const drainPace = 200 * time.Millisecond

// Drain hands the players over to another process listening on the same port
// (Config.ReusePort): it stops accepting and transfers everyone. ready, if set,
// runs right before each one: false holds that player back, to be asked again;
// true must mean its progress is saved and will not change. Clients older than
// 1.20.5 cannot be transferred and keep playing here until they leave. The rest
// of the server works as usual meanwhile. It returns when nobody is left in the
// whole Group (in this server, without one) or ctx ends; call Stop afterwards.
func (h *Host) Drain(ctx context.Context, ready func(*server.Player) bool) {
	h.listener.StopAccepting()
	h.log.Info("draining", "players", len(h.Server.Players()))
	sent := map[*server.Player]bool{}
	tick := time.NewTicker(drainPace)
	defer tick.Stop()
	for {
		left := false
		var next *server.Player
		for _, p := range h.Server.Players() {
			if p.Virtual() {
				continue
			}
			left = true
			if next == nil && !sent[p] && p.CanTransfer() && (ready == nil || ready(p)) {
				next = p
			}
		}
		// Somebody connected to another server of the group may still come here.
		if h.cfg.Group != nil {
			left = !h.cfg.Group.empty()
		}
		if !left {
			return
		}
		if next != nil {
			sent[next] = true
			h.handOver(ctx, next)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (h *Host) handOver(ctx context.Context, p *server.Player) {
	again := protocol.C("yellow", "Servidor atualizado. Entre novamente.")
	// Who is logging in goes back to the server it was on its way to.
	dest := h
	if home := p.Passport().Home; h.isLogin() && home != "" {
		if d := h.cfg.Group.Host(home); d != nil {
			dest = d
		}
	}
	_, port, _ := net.SplitHostPort(dest.Addr())
	var host string
	if a := dest.cfg.TransferAddr; a != "" {
		if ah, ap, err := net.SplitHostPort(a); err != nil {
			host = a
		} else if host = ah; ap != "" {
			port = ap
		}
	}
	h.vouch(ctx, ":"+port, p)
	sent := false
	// Unless moved or sent elsewhere, the address the client used is kept.
	if !p.Moved() && dest == h && dest.cfg.TransferAddr == "" {
		sent = p.Reconnect(again)
	} else if n, err := strconv.ParseUint(port, 10, 16); err == nil {
		sent = p.RedirectTo(host, uint16(n), again)
	}
	if !sent {
		p.Kick(again)
	}
}

// vouch records that p is about to arrive at the server of key, so that it lets
// p in without logging in again. Those still in the login or falling check rooms
// start over.
func (h *Host) vouch(ctx context.Context, key string, p *server.Player) {
	pending, _, _ := LoginState(p)
	// The falling check comes before the login: nothing is known of them yet.
	if h.accounts == nil || pending || p.Restricted() || InVerify(p.World()) || p.Protocol() < 766 {
		return
	}
	ip, err := netip.ParseAddr(p.IP())
	if err == nil {
		err = h.accounts.store.HandOff(ctx, key, p.Name(), ip.Unmap().WithZone(""), p.Online())
	}
	if err != nil {
		h.log.Warn("handoff, the player will log in again", "name", p.Name(), "err", err)
	}
}

// handoffKey names a server in the handoffs by its port alone, which is all
// that another server sending players to it knows.
func handoffKey(addr string) string {
	if _, port, err := net.SplitHostPort(addr); err == nil {
		return ":" + port
	}
	return addr
}
