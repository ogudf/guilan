// Package auth verifies logins (hybrid online mode), keeps the accounts of non
// premium players and resolves skins.
package auth

import (
	"context"
	"log/slog"
	"net/netip"
	"strings"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

// FallbackWindow is how long after a failed original login the same name and
// IP get the password screen instead.
const FallbackWindow = 60 * time.Second

// Authenticator is the hybrid online mode. Once the owner of an original nick
// has played here, the nick must be verified with Mojang, unless the owner
// registered a password (then a non premium client may use it). Until then, and
// for other names, non premium clients join offline and have to /login.
type Authenticator struct {
	mojang *Mojang
	store  *Store
	log    *slog.Logger
	armed  cache[struct{}] // name+IP that will get the password screen
}

var _ mcnet.Authenticator = (*Authenticator)(nil)

// NewAuthenticator builds the hybrid authenticator. store nil disables
// password logins of original nicks; log may be nil.
func NewAuthenticator(m *Mojang, store *Store, log *slog.Logger) *Authenticator {
	if log == nil {
		log = slog.Default()
	}
	return &Authenticator{mojang: m, store: store, log: log}
}

const lookupFailed = "Não foi possível consultar a Mojang. Tente novamente em instantes."

// Begin implements mcnet.Authenticator, for clients that send no UUID.
func (a *Authenticator) Begin(ctx context.Context, name string, ip netip.Addr) (bool, error) {
	return a.BeginUUID(ctx, name, ip, protocol.UUID{})
}

// BeginUUID is Begin with the UUID of the 1.19+ LoginStart (zero if absent).
// Without an answer from Mojang the login is refused, so a premium name is
// never let in unverified.
func (a *Authenticator) BeginUUID(ctx context.Context, name string, ip netip.Addr, hint protocol.UUID) (bool, error) {
	e, err := a.mojang.lookup(ctx, name)
	if err != nil {
		a.log.Warn("mojang lookup failed", "name", name, "err", err)
		return false, mcnet.Kick(lookupFailed)
	}
	if !e.Found {
		return false, nil
	}
	if a.store == nil {
		return true, nil
	}
	// Without the database nothing is known: require the original account.
	seen, err := a.store.seen(ctx, name, e.ID)
	if err != nil {
		return true, nil
	}
	acc, found, err := a.store.account(ctx, name)
	if err != nil {
		return true, nil
	}
	if seen && (!found || acc.PremiumID != e.ID) {
		return true, nil // no password to fall back to
	}
	if hint != (protocol.UUID{}) {
		id, _ := protocol.ParseUUID(e.ID)
		if hint != id {
			return false, nil
		}
	}
	// A non premium client usually gives up on the encryption request without
	// answering, so the fallback is armed now and disarmed by Verify.
	key := fallbackKey(name, ip)
	if _, at, ok := a.armed.get(key); ok && a.mojang.now().Sub(at) < FallbackWindow {
		a.armed.delete(key)
		return false, nil
	}
	a.armed.put(key, struct{}{}, a.mojang.now())
	return true, nil
}

func fallbackKey(name string, ip netip.Addr) string {
	return strings.ToLower(name) + "|" + ip.String()
}

// OfflineProfile is the identity of a login that Begin did not send to online
// verification. An original nick keeps its UUID and skin; Online stays false,
// so the player still has to /login.
func (a *Authenticator) OfflineProfile(ctx context.Context, name string, _ netip.Addr) (mcnet.Profile, error) {
	e, err := a.mojang.lookup(ctx, name)
	if err != nil {
		return mcnet.Profile{}, mcnet.Kick(lookupFailed)
	}
	if !e.Found {
		return mcnet.Profile{Name: name, UUID: protocol.OfflineUUID(name)}, nil
	}
	id, ok := protocol.ParseUUID(e.ID)
	if !ok || !strings.EqualFold(e.Name, name) {
		return mcnet.Profile{}, mcnet.Kick(lookupFailed)
	}
	props, err := a.mojang.textures(ctx, name, false)
	if err != nil {
		a.log.Warn("skin fetch failed", "skin", name, "err", err)
	}
	return mcnet.Profile{Name: e.Name, UUID: id, Properties: props}, nil
}

// Verify implements mcnet.Authenticator.
func (a *Authenticator) Verify(ctx context.Context, name, serverHash string, ip netip.Addr) (mcnet.Profile, error) {
	p, ok, err := a.mojang.hasJoined(ctx, name, serverHash)
	if err != nil {
		a.log.Warn("hasJoined failed", "name", name, "err", err)
		return mcnet.Profile{}, mcnet.Kick("Os servidores da Mojang não responderam. Tente novamente.")
	}
	id, valid := protocol.ParseUUID(p.ID)
	if !ok || !valid || !strings.EqualFold(p.Name, name) {
		msg := "Este nick pertence a uma conta original e a autenticação falhou."
		if _, _, armed := a.armed.get(fallbackKey(name, ip)); armed {
			msg += " Se você não usa a conta original (ou registrou uma senha para ela), reconecte em até 60 s."
		}
		return mcnet.Profile{}, mcnet.Kick(msg)
	}
	a.armed.delete(fallbackKey(name, ip))
	if a.store != nil {
		if err := a.store.markSeen(ctx, name, strings.ToLower(p.ID)); err != nil {
			a.log.Warn("could not record original player", "name", name, "err", err)
		}
	}
	return mcnet.Profile{Name: p.Name, UUID: id, Properties: p.props(), Online: true}, nil
}
