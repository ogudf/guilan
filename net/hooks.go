package mcnet

import (
	"context"
	"net/netip"

	"github.com/ogudf/guilan/protocol"
)

// KickError is an error whose message is shown to the player.
type KickError struct{ Reason protocol.Text }

func (e *KickError) Error() string { return e.Reason.Plain() }

// Kick builds a KickError with red text.
func Kick(msg string) error { return &KickError{protocol.C("red", msg)} }

// Profile is an authenticated (or offline) identity.
type Profile struct {
	Name       string
	UUID       protocol.UUID
	Properties []protocol.Property
	Online     bool // verified with Mojang
}

// Authenticator decides how each login is verified. Methods run on connection
// goroutines, concurrently, and must honor ctx.
type Authenticator interface {
	// Begin reports whether name must be verified online. A *KickError
	// refuses the login with its message.
	Begin(ctx context.Context, name string, ip netip.Addr) (online bool, err error)
	// Verify runs after encryption is set up; it calls hasJoined.
	Verify(ctx context.Context, name, serverHash string, ip netip.Addr) (Profile, error)
}

// The Authenticator may also implement these (login of original accounts with
// a password).

// UUIDBeginner replaces Begin and also receives the UUID a 1.19+ client claims
// in LoginStart (zero if absent). It is unverified input.
type UUIDBeginner interface {
	BeginUUID(ctx context.Context, name string, ip netip.Addr, uuid protocol.UUID) (online bool, err error)
}

// OfflineProfiler supplies the identity of a player that will not be verified
// online. A *KickError refuses the login. The profile is never marked Online.
type OfflineProfiler interface {
	OfflineProfile(ctx context.Context, name string, ip netip.Addr) (Profile, error)
}

// Offline accepts everyone without verification.
type Offline struct{}

// Begin implements Authenticator.
func (Offline) Begin(context.Context, string, netip.Addr) (bool, error) { return false, nil }

// Verify implements Authenticator.
func (Offline) Verify(context.Context, string, string, netip.Addr) (Profile, error) {
	return Profile{}, Kick("Modo online indisponível.")
}

// Action is a Guard decision.
type Action int

const (
	Allow Action = iota
	Deny
	// Reconnect refuses this attempt asking the player to join again.
	Reconnect
)

// Verdict is what a Guard returns; Reason is shown for Deny and Reconnect.
type Verdict struct {
	Action Action
	Reason protocol.Text
}

// Guard is the antibot hook. All methods are called concurrently and must be
// cheap; the implementation does its own locking.
type Guard interface {
	// Accept is called for every new TCP connection; Deny drops it silently.
	Accept(ip netip.Addr) Verdict
	// Status is called for server list pings.
	Status(ip netip.Addr) Verdict
	// LoginStart runs before any account or Mojang work.
	LoginStart(ip netip.Addr, name string) Verdict
	// Joined is called once the session entered play.
	Joined(s *Session)
	// Closed balances every allowed Accept.
	Closed(ip netip.Addr)
}

// NopGuard allows everything.
type NopGuard struct{}

func (NopGuard) Accept(netip.Addr) Verdict             { return Verdict{} }
func (NopGuard) Status(netip.Addr) Verdict             { return Verdict{} }
func (NopGuard) LoginStart(netip.Addr, string) Verdict { return Verdict{} }
func (NopGuard) Joined(*Session)                       {}
func (NopGuard) Closed(netip.Addr)                     {}

// StatusInfo is the dynamic part of a status response.
type StatusInfo struct {
	Online int
	Sample []Profile
}

// Receiver consumes a session's packets. All methods are called from the
// session's group thread, one at a time, and must not block.
type Receiver interface {
	// Filter runs once per decoded packet (anticheat); false drops it.
	Filter(p protocol.Packet) bool
	// Packet queues a packet; false means the queue is full, try again later.
	Packet(p protocol.Packet) bool
	// SetIsolated tells the game the session is being throttled.
	SetIsolated(bool)
	// Closed is called exactly once, after the last Packet.
	Closed()
}

// Backend is the game server.
type Backend interface {
	Status() StatusInfo
	// ReserveName claims a name (case-insensitively) until release is called.
	ReserveName(name string) (release func(), ok bool)
	// Join hands over a logged in session. On success the backend owns
	// release and must call it when the player is gone.
	Join(s *Session, p Profile, release func()) (Receiver, error)
}
