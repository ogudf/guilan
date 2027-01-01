// Package moderation is the server's roles (console, admin, mod) and
// punishments (ban, mute, warning, kick), with their commands. guilan.Start
// turns it on; a game asks Host.Roles what a player may do.
package moderation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ogudf/guilan/auth"
	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// Rank orders who may do what. Nobody punishes an equal or higher rank; the
// console outranks all.
type Rank int

// Ranks.
const (
	Player Rank = iota
	Mod
	Admin
	Console
)

// Saved roles.
const (
	RoleMod   = "mod"
	RoleAdmin = "admin"
)

// Punishment kinds.
const (
	KindBan  = "ban"
	KindMute = "mute"
	KindWarn = "warn"
	KindKick = "kick"
)

// Config is optional in every field.
type Config struct {
	// Operators are nicks that are always admin, besides Options.IsOp.
	Operators func() []string
	// DB is where to persist when the guilan has no accounts; with accounts
	// their database is used. With neither, everything lives in memory.
	DB *auth.DBConfig
	// Mute and Unmute let the game show muted chat its own way; restored is
	// true for mutes loaded at start. Without Mute the guilan drops the chat
	// of muted players. Unmute reports whether the player was muted.
	Mute   func(nick string, d time.Duration, reason string, restored bool)
	Unmute func(nick string) bool
	// Save hears every punishment given, lifted or shown, to keep it in the
	// game's own database: Nick, Kind and CreatedAt identify it, so save over
	// what has the same. Give them back with Roles.Load. It must not block; any
	// goroutine.
	Save func(PunishRow)
}

// RoleRow is the saved role of a nick.
type RoleRow struct {
	Nick      string    `gorm:"column:nick;size:16;primaryKey"` // lower case
	Role      string    `gorm:"column:role;size:8;not null"`
	By        string    `gorm:"column:granted_by;size:16;not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
}

// TableName implements gorm's Tabler.
func (RoleRow) TableName() string { return "roles" }

// PunishRow is one punishment; lifting it only marks it, so it stays in the
// history.
type PunishRow struct {
	ID        uint       `gorm:"column:id;primaryKey"`
	Nick      string     `gorm:"column:nick;size:16;not null;index"` // lower case
	Kind      string     `gorm:"column:kind;size:8;not null"`
	Reason    string     `gorm:"column:reason;size:256;not null"`
	By        string     `gorm:"column:issued_by;size:16;not null"`
	ByRank    int        `gorm:"column:issued_rank;not null"`
	CreatedAt time.Time  `gorm:"column:created_at;not null"`
	ExpiresAt *time.Time `gorm:"column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
	RevokedBy string     `gorm:"column:revoked_by;size:16;not null;default:''"`
	Seen      bool       `gorm:"column:seen;not null;default:false"` // warnings shown to the player
}

// TableName implements gorm's Tabler.
func (PunishRow) TableName() string { return "punishments" }

func (p PunishRow) active(now time.Time) bool {
	return p.RevokedAt == nil && (p.ExpiresAt == nil || now.Before(*p.ExpiresAt))
}

// Roles keeps roles, bans and mutes in memory, backed by the database.
// Punishments apply at once and are written when the database answers. Every
// method is safe from any goroutine.
type Roles struct {
	cfg      Config
	log      *slog.Logger
	srv      *server.Server
	operator func(string) bool // server.Options.IsOp of the game
	names    []string          // reserved names, never punished

	mu       sync.RWMutex
	memory   bool // no database at all
	loaded   bool
	roles    map[string]string    // nick -> role
	bans     map[string]PunishRow // nick -> active ban
	mutes    map[string]PunishRow
	touched  map[string]bool // kind+nick changed before loading
	past     []PunishRow     // history, only without a database
	disabled bool
	db       func() *gorm.DB

	qmu     sync.Mutex
	queue   []func(*gorm.DB) error
	wake    chan struct{}
	quit    chan struct{}
	done    chan struct{}
	started bool
}

// New builds the roles; guilan.Start attaches them to the server.
func New(cfg Config) *Roles {
	return &Roles{cfg: cfg, log: slog.Default(), memory: true, roles: map[string]string{}, bans: map[string]PunishRow{},
		mutes: map[string]PunishRow{}, touched: map[string]bool{}, db: func() *gorm.DB { return nil },
		wake: make(chan struct{}, 1), quit: make(chan struct{}), done: make(chan struct{})}
}

type greetedKey struct{}

// Options completes the server's: admins are operators and banned names are
// refused. Call it before server.New.
func (m *Roles) Options(opt server.Options) server.Options {
	m.operator, m.names = opt.IsOp, opt.ReservedNames
	if opt.Log != nil {
		m.log = opt.Log
	}
	refuse := opt.Refuse
	opt.IsOp = func(name string) bool { return m.Rank(name) >= Admin }
	if m.disabled {
		return opt
	}
	opt.Refuse = func(name string) string {
		if r, ok := m.get(KindBan, name); ok {
			return banMessage(r)
		}
		if refuse != nil {
			return refuse(name)
		}
		return ""
	}
	return opt
}

// Attach registers the commands and hooks; call it before the game's.
func (m *Roles) Attach(srv *server.Server) {
	m.srv = srv
	if m.disabled {
		return
	}
	m.commands()
	h := &srv.Hooks
	if m.cfg.Mute == nil {
		h.Chat.Always(server.Pass(func(e *server.ChatEvent) {
			if _, muted := m.get(KindMute, e.Player.Name()); muted {
				e.Cancelled = true
				e.Player.Message(red("Você está mutado."))
			}
		}))
	}
	h.EnterWorld.Always(server.Pass2(func(p *server.Player, w *server.World) {
		if w == srv.DefaultWorld() {
			m.greet(p)
		}
	}))
}

// Start loads the saved state once ready closes; db is the connection then.
func (m *Roles) Start(ready <-chan struct{}, db func() *gorm.DB) {
	m.mu.Lock()
	m.db, m.memory = db, false
	m.mu.Unlock()
	m.start(ready, db, m.restore)
}

// Database is Config.DB.
func (m *Roles) Database() *auth.DBConfig { return m.cfg.DB }

// Close writes what is queued. Call it before closing the database.
func (m *Roles) Close() { m.close() }

func (m *Roles) database() *gorm.DB {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.db()
}

// restore applies the loaded mutes and bans.
func (m *Roles) restore() {
	if m.disabled {
		return
	}
	m.mu.RLock()
	mutes := make([]PunishRow, 0, len(m.mutes))
	for _, r := range m.mutes {
		mutes = append(mutes, r)
	}
	m.mu.RUnlock()
	for _, r := range mutes {
		m.mute(r, true)
	}
	for _, p := range m.srv.Players() {
		if r, ok := m.get(KindBan, p.Name()); ok && !p.Virtual() {
			p.Kick(protocol.T(banMessage(r)))
		}
		m.srv.Commands.Refresh(p)
		p.Do(func() { p.SetValue(greetedKey{}, nil); m.greet(p) })
	}
}

// RankOf a player; nil is the console.
func (m *Roles) RankOf(p *server.Player) Rank {
	switch {
	case p == nil:
		return Console
	case p.Virtual():
		return Player
	}
	return m.Rank(p.Name())
}

// IsStaff reports a moderator or above (nil = console).
func (m *Roles) IsStaff(p *server.Player) bool { return m.RankOf(p) >= Mod }

// IsAdmin reports an admin or above (nil = console).
func (m *Roles) IsAdmin(p *server.Player) bool { return m.RankOf(p) >= Admin }

func (m *Roles) reserved(name string) bool {
	return slices.ContainsFunc(m.names, func(n string) bool { return strings.EqualFold(n, name) })
}

// greet shows, once per session, the warnings received while away.
func (m *Roles) greet(p *server.Player) {
	m.mu.RLock()
	memory := m.memory
	m.mu.RUnlock()
	if p.Virtual() || p.Restricted() {
		return
	}
	if memory {
		for _, r := range m.unseen(strings.ToLower(p.Name())) {
			warnPlayer(p, r.Reason)
			m.save(r)
		}
		return
	}
	if p.Value(greetedKey{}) != nil || m.database() == nil {
		return
	}
	p.SetValue(greetedKey{}, true)
	name := strings.ToLower(p.Name())
	m.srv.Async(func(ctx context.Context) {
		db := m.database()
		if db == nil {
			return
		}
		db = db.WithContext(ctx)
		var rows []PunishRow
		if db.Where("nick = ? AND kind = ? AND NOT seen AND revoked_at IS NULL", name, KindWarn).Find(&rows).Error == nil {
			for _, r := range rows {
				warnPlayer(p, r.Reason)
				db.Model(&r).Update("seen", true)
				r.Seen = true
				m.save(r)
			}
		}
	})
}

func red(s string) protocol.Text    { return protocol.C("red", s) }
func green(s string) protocol.Text  { return protocol.C("green", s) }
func yellow(s string) protocol.Text { return protocol.C("yellow", s) }

// clean removes formatting codes and control characters.
func clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '§' || unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, s))
}

// parseDuration reads "30s", "10m", "2h" or "7d".
func parseDuration(s string) (time.Duration, bool) {
	if len(s) < 2 {
		return 0, false
	}
	unit, ok := map[byte]time.Duration{'s': time.Second, 'm': time.Minute, 'h': time.Hour, 'd': 24 * time.Hour}[s[len(s)-1]]
	n, err := strconv.Atoi(s[:len(s)-1])
	if !ok || err != nil || n <= 0 || n > int(365*24*time.Hour/unit) {
		return 0, false
	}
	return time.Duration(n) * unit, true
}

// start loads the saved state, calls loaded once and then writes the queue.
func (m *Roles) start(ready <-chan struct{}, db func() *gorm.DB, loaded func()) {
	m.mu.Lock()
	m.db = db
	m.mu.Unlock()
	m.started = true
	go m.run(ready, db, loaded)
}

func (m *Roles) run(ready <-chan struct{}, source func() *gorm.DB, loaded func()) {
	defer close(m.done)
	select {
	case <-ready:
	case <-m.quit:
		return
	}
	db := source()
	if db == nil || !m.retry("load moderation", func() error { return m.load(db) }) {
		return
	}
	loaded()
	for {
		m.qmu.Lock()
		var op func(*gorm.DB) error
		if len(m.queue) > 0 {
			op = m.queue[0]
		}
		m.qmu.Unlock()
		if op == nil {
			select {
			case <-m.wake:
				continue
			case <-m.quit:
				return
			}
		}
		if !m.retry("save punishment", func() error { return op(db) }) {
			m.log.Warn("database unavailable, punishments not saved")
			return
		}
		m.qmu.Lock()
		m.queue = m.queue[1:]
		m.qmu.Unlock()
	}
}

// retry runs fn until it works. While closing it tries only once.
func (m *Roles) retry(what string, fn func() error) bool {
	for wait := time.Second; ; wait = min(wait*2, 30*time.Second) {
		err := fn()
		if err == nil {
			return true
		}
		m.log.Warn(what+" failed", "err", err)
		select {
		case <-m.quit:
			return false
		case <-time.After(wait):
		}
	}
}

func (m *Roles) close() {
	if m.started {
		close(m.quit)
		<-m.done
		m.started = false
	}
}

func (m *Roles) load(db *gorm.DB) error {
	if err := db.AutoMigrate(&RoleRow{}, &PunishRow{}); err != nil {
		return err
	}
	var roles []RoleRow
	if err := db.Find(&roles).Error; err != nil {
		return err
	}
	var rows []PunishRow
	err := db.Where("kind IN ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > ?)",
		[]string{KindBan, KindMute}, time.Now()).Order("created_at").Find(&rows).Error
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range roles {
		m.roles[r.Nick] = r.Role
	}
	for _, r := range rows {
		if !m.touched[r.Kind+r.Nick] {
			m.active(r.Kind)[r.Nick] = r
		}
	}
	m.loaded = true
	return nil
}

func (m *Roles) active(kind string) map[string]PunishRow {
	if kind == KindBan {
		return m.bans
	}
	return m.mutes
}

func (m *Roles) write(op func(*gorm.DB) error) {
	if m.memory {
		return
	}
	m.qmu.Lock()
	m.queue = append(m.queue, op)
	m.qmu.Unlock()
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

func (m *Roles) env(name string) bool {
	if m.cfg.Operators != nil && slices.ContainsFunc(m.cfg.Operators(), func(o string) bool { return strings.EqualFold(o, name) }) {
		return true
	}
	return m.operator != nil && m.operator(name)
}

// Role is the saved role of a nick: "mod", "admin" or "".
func (m *Roles) Role(name string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.roles[strings.ToLower(name)]
}

// Rank of a nick. Fixed operators are admins.
func (m *Roles) Rank(name string) Rank {
	switch role := m.Role(name); {
	case m.env(name) || role == RoleAdmin:
		return Admin
	case role == RoleMod:
		return Mod
	}
	return Player
}

// get is the active ban or mute of a nick.
func (m *Roles) get(kind, name string) (PunishRow, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.active(kind)[strings.ToLower(name)]
	return r, ok && r.active(time.Now())
}

// punish records a punishment; a new ban or mute replaces the old.
func (m *Roles) punish(row PunishRow) PunishRow {
	row.Nick, row.CreatedAt = strings.ToLower(row.Nick), time.Now()
	lasting := row.Kind == KindBan || row.Kind == KindMute
	var old []PunishRow
	m.mu.Lock()
	if lasting {
		old = m.markRevoked(row.Kind, row.Nick, row.By, row.CreatedAt)
		m.active(row.Kind)[row.Nick] = row
		m.touched[row.Kind+row.Nick] = true
	}
	if m.memory {
		m.past = append(m.past, row)
	}
	m.mu.Unlock()
	for _, r := range old {
		m.save(r)
	}
	m.save(row)
	m.write(func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			if lasting {
				if err := revoke(tx, row.Kind, row.Nick, row.By, row.CreatedAt); err != nil {
					return err
				}
			}
			r := row
			return tx.Create(&r).Error
		})
	})
	return row
}

// markRevoked removes the ban or mute in memory and returns it as revoked. The
// caller holds mu.
func (m *Roles) markRevoked(kind, nick, by string, at time.Time) []PunishRow {
	r, ok := m.active(kind)[nick]
	if !ok {
		return nil
	}
	delete(m.active(kind), nick)
	for i, h := range m.past {
		if h.Nick == nick && h.Kind == kind && h.CreatedAt.Equal(r.CreatedAt) {
			m.past[i].RevokedAt, m.past[i].RevokedBy = &at, by
		}
	}
	r.RevokedAt, r.RevokedBy = &at, by
	return []PunishRow{r}
}

func revoke(db *gorm.DB, kind, nick, by string, at time.Time) error {
	return db.Model(&PunishRow{}).Where("nick = ? AND kind = ? AND revoked_at IS NULL", nick, kind).
		Updates(map[string]any{"revoked_at": at, "revoked_by": by}).Error
}

// lift removes a ban or mute.
func (m *Roles) lift(kind, name, by string) {
	nick, now := strings.ToLower(name), time.Now()
	m.mu.Lock()
	old := m.markRevoked(kind, nick, by, now)
	m.touched[kind+nick] = true
	m.mu.Unlock()
	for _, r := range old {
		m.save(r)
	}
	m.write(func(db *gorm.DB) error { return revoke(db, kind, nick, by, now) })
}

var ErrNoDB = errors.New("banco indisponível, tente mais tarde")

// SetRole saves a role ("" removes it) and updates the command list of the
// player if online. It blocks, and checks no permission.
func (m *Roles) SetRole(ctx context.Context, name, role, by string) error {
	nick := strings.ToLower(name)
	m.mu.RLock()
	db, loaded, memory := m.db(), m.loaded, m.memory
	m.mu.RUnlock()
	if !memory {
		if db == nil || !loaded {
			return ErrNoDB
		}
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		db = db.WithContext(ctx)
		var err error
		if role == "" {
			err = db.Delete(&RoleRow{}, "nick = ?", nick).Error
		} else {
			err = db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "nick"}}, UpdateAll: true}).
				Create(&RoleRow{Nick: nick, Role: role, By: by, CreatedAt: time.Now()}).Error
		}
		if err != nil {
			m.log.Warn("save role", "err", err)
			return ErrNoDB
		}
	}
	m.mu.Lock()
	if role == "" {
		delete(m.roles, nick)
	} else {
		m.roles[nick] = role
	}
	m.mu.Unlock()
	if m.srv != nil {
		if p := m.srv.Player(nick); p != nil {
			m.srv.Commands.Refresh(p)
		}
	}
	return nil
}

func banMessage(r PunishRow) string {
	until := "permanentemente"
	if r.ExpiresAt != nil {
		until = "até " + r.ExpiresAt.Format("02/01/2006 15:04")
	}
	return "Você está banido " + until + ".\nMotivo: " + r.Reason
}

func actorName(c *server.CommandContext) string {
	if c.Player == nil {
		return "console"
	}
	return c.Player.Name()
}

// replier answers a command after its handler returned.
func (m *Roles) replier(c *server.CommandContext) func(protocol.Text) {
	if p := c.Player; p != nil {
		return p.Message
	}
	return func(t protocol.Text) { m.srv.Post(func() { c.Reply(t) }) }
}

// target checks the nick of a punishment command and the hierarchy.
func (m *Roles) target(c *server.CommandContext, usage string) (string, bool) {
	if len(c.Args) == 0 || !mcnet.ValidName(c.Args[0]) || m.reserved(c.Args[0]) {
		c.Reply(red("Uso: " + usage))
		return "", false
	}
	if m.RankOf(c.Player) <= m.Rank(c.Args[0]) {
		c.Reply(red("Você não pode punir quem tem cargo igual ou superior ao seu."))
		return "", false
	}
	return c.Args[0], true
}

// row parses "[tempo] [motivo]" after the nick.
func (m *Roles) row(c *server.CommandContext, kind, nick string, timed bool) PunishRow {
	rest := c.Args[1:]
	r := PunishRow{Nick: nick, Kind: kind, By: actorName(c), ByRank: int(m.RankOf(c.Player))}
	if timed && len(rest) > 0 {
		if d, ok := parseDuration(rest[0]); ok {
			rest = rest[1:]
			if d > 0 {
				until := time.Now().Add(d)
				r.ExpiresAt = &until
			}
		}
	}
	r.Reason = clip(clean(strings.Join(rest, " ")), 200)
	return r
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// mayLift refuses undoing what a higher rank did.
func (m *Roles) mayLift(c *server.CommandContext, kind, nick string) bool {
	if r, ok := m.get(kind, nick); ok && Rank(r.ByRank) > m.RankOf(c.Player) {
		c.Reply(red("Essa punição foi aplicada por um cargo superior ao seu."))
		return false
	}
	return true
}

func (m *Roles) commands() {
	reg := m.srv.Commands.Register
	staff := func(name, help string, run func(*server.CommandContext), aliases ...string) {
		reg(server.Command{Name: name, Aliases: aliases, Help: help, Allow: m.IsStaff, Run: run})
	}
	staff("mutar", "/mutar <nick> [tempo] [motivo]", func(c *server.CommandContext) {
		nick, ok := m.target(c, "/mutar <nick> [tempo] [motivo]")
		if !ok || !m.mayLift(c, KindMute, nick) {
			return
		}
		m.apply(m.row(c, KindMute, nick, true))
		c.Reply(green(nick + " mutado."))
	})
	staff("desmutar", "/desmutar <nick>", func(c *server.CommandContext) {
		nick, ok := m.target(c, "/desmutar <nick>")
		if !ok || !m.mayLift(c, KindMute, nick) {
			return
		}
		_, saved := m.get(KindMute, nick)
		if (m.cfg.Unmute == nil || !m.cfg.Unmute(nick)) && !saved {
			c.Reply(red("Esse jogador não está mutado."))
			return
		}
		m.lift(KindMute, nick, actorName(c))
		c.Reply(green(nick + " desmutado."))
	})
	staff("kick", "/kick <nick> [motivo]", func(c *server.CommandContext) {
		nick, ok := m.target(c, "/kick <nick> [motivo]")
		if !ok {
			return
		}
		t := m.srv.Player(nick)
		if t == nil {
			c.Reply(red("Jogador não encontrado."))
			return
		}
		m.apply(m.row(c, KindKick, t.Name(), false))
		c.Reply(green("Expulso."))
	}, "expulsar")
	staff("banir", "/banir <nick> [tempo] [motivo]", func(c *server.CommandContext) {
		nick, ok := m.target(c, "/banir <nick> [tempo] [motivo]")
		if !ok || !m.mayLift(c, KindBan, nick) {
			return
		}
		m.apply(m.row(c, KindBan, nick, true))
		c.Reply(green(nick + " banido."))
	}, "ban")
	staff("desbanir", "/desbanir <nick>", func(c *server.CommandContext) {
		nick, ok := m.target(c, "/desbanir <nick>")
		if !ok || !m.mayLift(c, KindBan, nick) {
			return
		}
		// Not only known bans: before the database answers none is.
		m.lift(KindBan, nick, actorName(c))
		c.Reply(green(nick + " desbanido."))
	}, "unban")
	staff("warn", "/warn <nick> <motivo>", func(c *server.CommandContext) {
		nick, ok := m.target(c, "/warn <nick> <motivo>")
		if !ok {
			return
		}
		r := m.row(c, KindWarn, nick, false)
		if r.Reason == "" {
			c.Reply(red("Uso: /warn <nick> <motivo>"))
			return
		}
		m.apply(r)
		c.Reply(green(nick + " avisado."))
	}, "aviso", "avisar")
	staff("historico", "/historico <nick>", m.history)

	reg(server.Command{Name: "setmod", Help: "/setmod <nick> [remover]", Allow: m.IsAdmin, Run: func(c *server.CommandContext) { m.setRole(c, RoleMod) }})
	// Console only: no player is allowed.
	reg(server.Command{Name: "setadmin", Help: "/setadmin <nick> [remover] (console)", Allow: func(*server.Player) bool { return false },
		Run: func(c *server.CommandContext) { m.setRole(c, RoleAdmin) }})
}

func warnPlayer(p *server.Player, reason string) {
	p.Title(protocol.C("red", "Aviso!"), protocol.C("yellow", reason), 10, 100, 20)
	p.Message(protocol.C("red", "Você recebeu um aviso da moderação: "+reason))
}

func (m *Roles) setRole(c *server.CommandContext, role string) {
	remove := len(c.Args) == 2 && strings.EqualFold(c.Args[1], "remover")
	if len(c.Args) < 1 || len(c.Args) > 2 || len(c.Args) == 2 && !remove || !mcnet.ValidName(c.Args[0]) || m.reserved(c.Args[0]) {
		c.Reply(red("Uso: /set" + role + " <nick> [remover]"))
		return
	}
	nick, actor := c.Args[0], actorName(c)
	current := m.Role(nick)
	switch {
	case m.env(nick):
		c.Reply(red(nick + " é operador pelo .env (OPERATORS), que vale como admin; altere o arquivo."))
		return
	case role == RoleMod && current == RoleAdmin:
		c.Reply(red(nick + " é admin; use /setadmin " + nick + " remover no console."))
		return
	case remove && current != role:
		c.Reply(red(nick + " não é " + role + "."))
		return
	}
	save, done := role, nick+" agora é "+role+"."
	if remove {
		save, done = "", nick+" não é mais "+role+"."
	}
	reply := m.replier(c)
	m.srv.Async(func(ctx context.Context) {
		if err := m.SetRole(ctx, nick, save, actor); err != nil {
			reply(red("Não foi possível: " + err.Error()))
			return
		}
		m.log.Info("role changed", "nick", nick, "role", save, "by", actor)
		reply(green(done))
		if p := m.srv.Player(nick); p != nil {
			m.srv.Commands.Refresh(p)
			p.Message(yellow(done))
		} else if db := m.database(); db != nil && !remove {
			var n int64
			if db.Migrator().HasTable(&auth.Account{}) && db.Model(&auth.Account{}).Where("nick = ?", strings.ToLower(nick)).Count(&n).Error == nil && n == 0 {
				reply(yellow("Atenção: não há conta com senha para " + nick + ". Se o nick não for original, quem o registrar primeiro herda o cargo."))
			}
		}
	})
}

func (m *Roles) history(c *server.CommandContext) {
	if len(c.Args) != 1 || !mcnet.ValidName(c.Args[0]) {
		c.Reply(red("Uso: /historico <nick>"))
		return
	}
	nick, reply := strings.ToLower(c.Args[0]), m.replier(c)
	m.srv.Async(func(ctx context.Context) {
		rows, err := m.History(ctx, nick)
		if err != nil {
			reply(red(err.Error()))
			return
		}
		total := len(rows)
		rows = rows[:min(total, 15)]
		reply(yellow(fmt.Sprintf("Histórico de %s: %d punição(ões).", nick, total)))
		now := time.Now()
		for _, r := range rows {
			state := ""
			switch {
			case r.RevokedAt != nil:
				state = " (retirada por " + r.RevokedBy + ")"
			case (r.Kind == KindBan || r.Kind == KindMute) && r.active(now):
				state = " (ativa)"
			}
			if r.ExpiresAt != nil {
				state += " até " + r.ExpiresAt.Format("02/01 15:04")
			}
			reply(protocol.T(fmt.Sprintf("%s %s por %s: %s%s", r.CreatedAt.Format("02/01/2006 15:04"), r.Kind, r.By, r.Reason, state)))
		}
	})
}
