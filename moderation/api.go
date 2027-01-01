package moderation

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

// API errors.
var (
	ErrDisabled = errors.New("moderação desligada")
	ErrInvalid  = errors.New("punição inválida")
)

// Disable turns moderation off: no commands, and nobody is banned, muted or
// warned. Ranks keep working. Call it before Options and Attach.
func (m *Roles) Disable() { m.disabled = true }

// Punish gives a punishment and applies it at once: a ban disconnects, a mute
// silences, a warning is shown (or kept for when the player returns) and a kick
// disconnects whoever is online. d is how long a ban or mute lasts, 0 for
// ever. by is who did it: a staff nick, or any other name, which counts as the
// console. It checks no permission. Safe from any goroutine.
func (m *Roles) Punish(kind, nick, reason, by string, d time.Duration) (PunishRow, error) {
	switch {
	case m.disabled:
		return PunishRow{}, ErrDisabled
	case !slices.Contains([]string{KindBan, KindMute, KindWarn, KindKick}, kind) ||
		!mcnet.ValidName(nick) || m.reserved(nick) || d < 0:
		return PunishRow{}, ErrInvalid
	}
	rank := m.Rank(by)
	if rank < Mod {
		rank = Console
	}
	r := PunishRow{Nick: nick, Kind: kind, Reason: clip(clean(reason), 200), By: clip(by, 16), ByRank: int(rank)}
	if d > 0 && (kind == KindBan || kind == KindMute) {
		until := time.Now().Add(d)
		r.ExpiresAt = &until
	}
	return m.apply(r), nil
}

// apply saves a punishment and makes it felt.
func (m *Roles) apply(r PunishRow) PunishRow {
	if r.Reason == "" {
		switch r.Kind {
		case KindKick:
			r.Reason = "Expulso por um moderador."
		case KindBan:
			r.Reason = "sem motivo informado"
		}
	}
	t := m.srv.Player(r.Nick)
	if r.Kind == KindWarn && t != nil && !t.Restricted() {
		warnPlayer(t, r.Reason)
		r.Seen = true
	}
	r = m.punish(r)
	switch r.Kind {
	case KindMute:
		m.mute(r, false)
	case KindKick:
		if t != nil {
			t.Kick(protocol.T(r.Reason))
		}
	case KindBan:
		if t != nil && !t.Virtual() {
			t.Kick(protocol.T(banMessage(r)))
		}
	}
	return r
}

// mute tells the game about a mute.
func (m *Roles) mute(r PunishRow, restored bool) {
	if m.cfg.Mute == nil {
		return
	}
	var d time.Duration
	if r.ExpiresAt != nil {
		if d = time.Until(*r.ExpiresAt); d <= 0 {
			return
		}
	}
	m.cfg.Mute(r.Nick, d, r.Reason, restored)
}

// Revoke lifts the ban or mute of a nick; false if there was none known. It
// checks no permission.
func (m *Roles) Revoke(kind, nick, by string) bool {
	if m.disabled || kind != KindBan && kind != KindMute {
		return false
	}
	_, ok := m.get(kind, nick)
	unmuted := kind == KindMute && m.cfg.Unmute != nil && m.cfg.Unmute(strings.ToLower(nick))
	m.lift(kind, nick, clip(by, 16))
	return ok || unmuted
}

// Active is the ban or mute in force on a nick.
func (m *Roles) Active(kind, nick string) (PunishRow, bool) {
	if m.disabled || kind != KindBan && kind != KindMute {
		return PunishRow{}, false
	}
	return m.get(kind, nick)
}

// History is every punishment of a nick, newest first: from the database, or
// without one from memory (given since the start, and those of Load). It
// blocks.
func (m *Roles) History(ctx context.Context, nick string) ([]PunishRow, error) {
	nick = strings.ToLower(nick)
	m.mu.RLock()
	db, memory := m.db(), m.memory
	var rows []PunishRow
	if memory {
		for _, r := range m.past {
			if r.Nick == nick {
				rows = append(rows, r)
			}
		}
	}
	m.mu.RUnlock()
	if memory {
		slices.SortStableFunc(rows, func(a, b PunishRow) int { return b.CreatedAt.Compare(a.CreatedAt) })
		return rows, nil
	}
	if db == nil {
		return nil, ErrNoDB
	}
	if err := db.WithContext(ctx).Where("nick = ?", nick).Order("created_at desc").Find(&rows).Error; err != nil {
		m.log.Warn("punishment history", "err", err)
		return nil, ErrNoDB
	}
	return rows, nil
}

// Load gives back punishments that the game saved itself (see Config.Save), for
// servers without the database of the guilan. Bans and mutes still in force
// apply at once. Call it in Setup or later.
func (m *Roles) Load(rows ...PunishRow) {
	if m.disabled {
		return
	}
	now := time.Now()
	for _, r := range rows {
		r.Nick = strings.ToLower(r.Nick)
		lasting := (r.Kind == KindBan || r.Kind == KindMute) && r.active(now)
		m.mu.Lock()
		m.past = append(m.past, r)
		if lasting {
			m.active(r.Kind)[r.Nick] = r
		}
		m.mu.Unlock()
		if !lasting || m.srv == nil {
			continue
		}
		if r.Kind == KindMute {
			m.mute(r, true)
		} else if p := m.srv.Player(r.Nick); p != nil && !p.Virtual() {
			p.Kick(protocol.T(banMessage(r)))
		}
	}
}

// unseen takes the warnings in memory not yet shown to a nick.
func (m *Roles) unseen(nick string) (rows []PunishRow) {
	m.mu.Lock()
	for i, r := range m.past {
		if r.Nick == nick && r.Kind == KindWarn && !r.Seen && r.RevokedAt == nil {
			m.past[i].Seen = true
			rows = append(rows, m.past[i])
		}
	}
	m.mu.Unlock()
	return rows
}

func (m *Roles) save(r PunishRow) {
	if m.cfg.Save != nil {
		m.cfg.Save(r)
	}
}
