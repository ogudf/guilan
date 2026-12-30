// Package antibot implements mcnet.Guard: per-IP and global rate limits,
// attack mode, temporary in-memory bans and the post-join behaviour checks.
// One client per IP and in-play packet flood are handled by the network.
package antibot

import (
	"math"
	"net/netip"
	"strings"
	"sync"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

// Config holds the limits. Zero numeric values disable the respective limit.
type Config struct {
	Enabled bool

	ConnPerIP          int     // simultaneous connections
	ConnRate           float64 // new connections per second per IP
	ConnBurst          float64
	StatusRate         float64 // pings per second per IP
	StatusBurst        float64
	LoginRate          float64 // logins per second per IP
	LoginBurst         float64
	GlobalLoginRate    float64 // logins per second, all IPs
	GlobalLoginBurst   float64
	AttackLogins       int // login attempts in AttackWindow that start attack mode
	AttackWindow       time.Duration
	AttackCalm         time.Duration // quiet time that ends it
	PingMemory         time.Duration // attack mode: how recent the ping must be
	ReconnectWindow    time.Duration // attack mode: time to join again
	Strikes            int           // refusals within a minute that ban the IP
	BanTime            time.Duration
	RegistrationsPerIP int // per hour
	DuplicateAccounts  int // accounts sending the same text that get it blocked
	DuplicateWindow    time.Duration
	MovementStrikes    int // falls against gravity in MovementWindow that remove a player
	MovementWindow     time.Duration
	MovementSilence    time.Duration  // time without a position packet that removes a player
	ProbeEvery         time.Duration  // attack mode: how often each player is pushed to see if it moves
	Allow              []netip.Prefix // exempt from every limit
}

// DefaultAllow is localhost and private networks.
func DefaultAllow() []netip.Prefix {
	var out []netip.Prefix
	for _, s := range []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7", "fe80::/10"} {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}

// DefaultConfig returns limits far above what a real player does. Nobody is
// exempt; see DefaultAllow.
func DefaultConfig() Config {
	return Config{
		Enabled:   true,
		ConnPerIP: 6, ConnRate: 3, ConnBurst: 15,
		StatusRate: 2, StatusBurst: 20,
		LoginRate: 0.5, LoginBurst: 6,
		GlobalLoginRate: 10, GlobalLoginBurst: 30,
		AttackLogins: 30, AttackWindow: 10 * time.Second, AttackCalm: time.Minute,
		PingMemory: 5 * time.Minute, ReconnectWindow: time.Minute,
		Strikes: 30, BanTime: 10 * time.Minute,
		RegistrationsPerIP: 3,
		DuplicateAccounts:  3, DuplicateWindow: 30 * time.Second,
		MovementStrikes: 10, MovementWindow: 30 * time.Second,
		MovementSilence: 30 * time.Second, ProbeEvery: 30 * time.Second,
	}
}

// Mode forces attack mode on or off.
type Mode int

const (
	Auto Mode = iota
	ForceOn
	ForceOff
)

// Stats are the panel counters.
type Stats struct {
	Refused uint64
	Attack  bool
	Blocked map[netip.Addr]time.Time // IP (or /64) to ban expiry
}

type bucket struct {
	tokens float64
	last   time.Time
}

func (b *bucket) take(now time.Time, rate, burst float64) bool {
	if rate <= 0 {
		return true
	}
	if b.last.IsZero() {
		b.tokens = burst
	} else if d := now.Sub(b.last).Seconds(); d > 0 {
		b.tokens = math.Min(burst, b.tokens+d*rate)
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

type ipState struct {
	open                 int
	conn, status, login  bucket
	pinged, reconnect    time.Time
	strikes              int
	strikeStart, banned  time.Time
	registrations        []time.Time
	verified, lastActive time.Time
	suspect              time.Time // until then, joining requires verification
}

type message struct {
	senders map[string]struct{}
	first   time.Time
}

// maxEntries bounds memory under a distributed flood.
const maxEntries = 1 << 16

// Guard is safe for concurrent use.
type Guard struct {
	cfg func() Config
	now func() time.Time

	mu          sync.Mutex
	ips         map[netip.Addr]*ipState
	global      bucket
	attempts    []time.Time
	attack      bool
	attackLast  time.Time
	mode        Mode
	refused     uint64
	messages    map[string]*message
	lastCleanup time.Time
}

var _ mcnet.Guard = (*Guard)(nil)

// New builds a Guard. cfg is read on every call (nil = defaults), so changes
// apply while running.
func New(cfg func() Config) *Guard {
	if cfg == nil {
		d := DefaultConfig()
		cfg = func() Config { return d }
	}
	return &Guard{cfg: cfg, now: time.Now, ips: map[netip.Addr]*ipState{}, messages: map[string]*message{}}
}

// key groups IPv6 by /64, the usual size of one customer.
func key(ip netip.Addr) netip.Addr {
	ip = ip.Unmap()
	if ip.Is6() {
		if p, err := ip.Prefix(64); err == nil {
			return p.Addr()
		}
	}
	return ip
}

func allowed(c Config, ip netip.Addr) bool {
	if !c.Enabled {
		return true
	}
	ip = ip.Unmap().WithZone("")
	for _, p := range c.Allow {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// state returns nil when the table is full and ip is new.
func (g *Guard) state(c Config, ip netip.Addr, now time.Time) *ipState {
	g.cleanup(c, now)
	k := key(ip)
	s := g.ips[k]
	if s == nil {
		if len(g.ips) >= maxEntries {
			return nil
		}
		s = &ipState{}
		g.ips[k] = s
	}
	s.lastActive = now
	return s
}

func (g *Guard) cleanup(c Config, now time.Time) {
	if now.Sub(g.lastCleanup) < time.Minute {
		return
	}
	g.lastCleanup = now
	keep := max(c.PingMemory, time.Hour)
	for k, s := range g.ips {
		if s.open == 0 && now.After(s.banned) && now.Sub(s.lastActive) > keep {
			delete(g.ips, k)
		}
	}
	for k, m := range g.messages {
		if now.Sub(m.first) > c.DuplicateWindow {
			delete(g.messages, k)
		}
	}
}

func (g *Guard) strike(c Config, s *ipState, now time.Time) {
	g.refused++
	if s == nil || c.Strikes <= 0 {
		return
	}
	if now.Sub(s.strikeStart) > time.Minute {
		s.strikeStart, s.strikes = now, 0
	}
	if s.strikes++; s.strikes >= c.Strikes {
		s.banned, s.strikes = now.Add(c.BanTime), 0
	}
}

func deny(msg string) mcnet.Verdict {
	return mcnet.Verdict{Action: mcnet.Deny, Reason: protocol.C("red", msg)}
}

// Accept implements mcnet.Guard. Every Allow is balanced by Closed.
func (g *Guard) Accept(ip netip.Addr) mcnet.Verdict {
	c := g.cfg()
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	s := g.state(c, ip, now)
	if !allowed(c, ip) {
		if s == nil {
			g.refused++
			return deny("Servidor ocupado.")
		}
		if now.Before(s.banned) {
			g.refused++
			return deny("IP bloqueado temporariamente.")
		}
		if (c.ConnPerIP > 0 && s.open >= c.ConnPerIP) || !s.conn.take(now, c.ConnRate, c.ConnBurst) {
			g.strike(c, s, now)
			return deny("Muitas conexões.")
		}
	}
	if s != nil {
		s.open++
	}
	return mcnet.Verdict{}
}

// Closed implements mcnet.Guard.
func (g *Guard) Closed(ip netip.Addr) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if s := g.ips[key(ip)]; s != nil && s.open > 0 {
		s.open--
	}
}

// Status implements mcnet.Guard.
func (g *Guard) Status(ip netip.Addr) mcnet.Verdict {
	c := g.cfg()
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	s := g.state(c, ip, now)
	if s == nil {
		return mcnet.Verdict{}
	}
	if !allowed(c, ip) && !s.status.take(now, c.StatusRate, c.StatusBurst) {
		g.strike(c, s, now)
		return deny("Muitos pings.")
	}
	s.pinged = now
	return mcnet.Verdict{}
}

// LoginStart implements mcnet.Guard.
func (g *Guard) LoginStart(ip netip.Addr, _ string) mcnet.Verdict {
	c := g.cfg()
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	if allowed(c, ip) {
		return mcnet.Verdict{}
	}
	s := g.state(c, ip, now)
	if s == nil || !s.login.take(now, c.LoginRate, c.LoginBurst) {
		g.strike(c, s, now)
		return deny("Muitas tentativas. Aguarde um pouco.")
	}
	g.countAttempt(c, now)
	if !g.global.take(now, c.GlobalLoginRate, c.GlobalLoginBurst) {
		g.refused++
		return deny("Muitos jogadores entrando. Tente novamente.")
	}
	if !g.underAttack(c, now) || now.Sub(s.verified) < time.Hour {
		return mcnet.Verdict{}
	}
	if s.pinged.IsZero() || now.Sub(s.pinged) > c.PingMemory {
		g.refused++
		return deny("Proteção ativa: atualize a lista de servidores e entre de novo.")
	}
	if s.reconnect.IsZero() || now.Sub(s.reconnect) > c.ReconnectWindow {
		s.reconnect = now
		g.refused++
		return mcnet.Verdict{Action: mcnet.Reconnect, Reason: protocol.C("yellow", "Verificação concluída. Entre novamente.")}
	}
	return mcnet.Verdict{}
}

func (g *Guard) countAttempt(c Config, now time.Time) {
	if c.AttackLogins <= 0 {
		return
	}
	g.attempts = append(g.attempts, now)
	i := 0
	for i < len(g.attempts) && (now.Sub(g.attempts[i]) > c.AttackWindow || len(g.attempts)-i > c.AttackLogins) {
		i++
	}
	g.attempts = g.attempts[i:]
	if len(g.attempts) >= c.AttackLogins {
		g.attack, g.attackLast = true, now
	}
}

func (g *Guard) underAttack(c Config, now time.Time) bool {
	switch g.mode {
	case ForceOn:
		return true
	case ForceOff:
		return false
	}
	if g.attack && now.Sub(g.attackLast) > c.AttackCalm {
		g.attack = false
	}
	return g.attack
}

// Joined implements mcnet.Guard. The game asks NeedsVerification and feeds a
// Verifier, since physics needs the player's movement.
func (g *Guard) Joined(*mcnet.Session) {}

// NeedsVerification reports whether a player who just joined from ip must pass
// the falling check before reaching the spawn.
func (g *Guard) NeedsVerification(ip netip.Addr) bool {
	c := g.cfg()
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	if allowed(c, ip) {
		return false
	}
	s := g.ips[key(ip)]
	if s != nil && now.Before(s.suspect) {
		return true
	}
	if !g.underAttack(c, now) {
		return false
	}
	return s == nil || now.Sub(s.verified) >= time.Hour
}

// Verified records that ip passed the check.
func (g *Guard) Verified(ip netip.Addr) {
	c := g.cfg()
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	if s := g.state(c, ip, now); s != nil {
		s.verified, s.suspect = now, time.Time{}
	}
}

// Exempt reports that no check applies to ip.
func (g *Guard) Exempt(ip netip.Addr) bool { return allowed(g.cfg(), ip) }

// Failed records that a player from ip did not move like a real client: it
// counts a strike, and joining again requires the falling check.
func (g *Guard) Failed(ip netip.Addr) {
	c := g.cfg()
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	if allowed(c, ip) {
		return
	}
	s := g.state(c, ip, now)
	if s != nil {
		s.verified, s.suspect = time.Time{}, now.Add(time.Hour)
	}
	g.strike(c, s, now)
}

// Register reports whether ip may create another account, and counts it.
func (g *Guard) Register(ip netip.Addr) bool {
	c := g.cfg()
	g.mu.Lock()
	defer g.mu.Unlock()
	if c.RegistrationsPerIP <= 0 || allowed(c, ip) {
		return true
	}
	now := g.now()
	s := g.state(c, ip, now)
	if s == nil {
		return false
	}
	for len(s.registrations) > 0 && now.Sub(s.registrations[0]) > time.Hour {
		s.registrations = s.registrations[1:]
	}
	if len(s.registrations) >= c.RegistrationsPerIP {
		return false
	}
	s.registrations = append(s.registrations, now)
	return true
}

// Chat reports whether msg may be shown: the same long text coming from many
// accounts is blocked. Short greetings are never blocked.
func (g *Guard) Chat(ip netip.Addr, name, msg string) bool {
	c := g.cfg()
	msg = strings.Join(strings.Fields(strings.ToLower(msg)), " ")
	if c.DuplicateAccounts <= 0 || allowed(c, ip) || len([]rune(msg)) < 12 {
		return true
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	g.cleanup(c, now)
	m := g.messages[msg]
	if m == nil || now.Sub(m.first) > c.DuplicateWindow {
		if len(g.messages) >= maxEntries {
			return true
		}
		m = &message{senders: map[string]struct{}{}, first: now}
		g.messages[msg] = m
	}
	if len(m.senders) < c.DuplicateAccounts {
		m.senders[strings.ToLower(name)] = struct{}{}
	}
	return len(m.senders) < c.DuplicateAccounts
}

// SetMode forces or releases attack mode (panel).
func (g *Guard) SetMode(m Mode) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.mode = m
	if m == Auto {
		g.attack, g.attempts = false, nil
	}
}

// Ban blocks an IP for d.
func (g *Guard) Ban(ip netip.Addr, d time.Duration) {
	c := g.cfg()
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	if s := g.state(c, ip, now); s != nil {
		s.banned = now.Add(d)
	}
}

// Unban removes a block.
func (g *Guard) Unban(ip netip.Addr) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if s := g.ips[key(ip)]; s != nil {
		s.banned, s.strikes = time.Time{}, 0
	}
}

// Attack reports whether attack mode is on.
func (g *Guard) Attack() bool {
	c := g.cfg()
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.underAttack(c, g.now())
}

// Stats returns a copy of the counters.
func (g *Guard) Stats() Stats {
	c := g.cfg()
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	st := Stats{Refused: g.refused, Attack: g.underAttack(c, now), Blocked: map[netip.Addr]time.Time{}}
	for ip, s := range g.ips {
		if now.Before(s.banned) {
			st.Blocked[ip] = s.banned
		}
	}
	return st
}
