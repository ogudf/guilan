package auth

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

// SkinCooldown is the minimum time between /skin changes of one player.
const SkinCooldown = 10 * time.Second

// Skins is the native skin restorer. Choices live only in memory. Its methods
// block on Mojang and must run outside the game goroutine.
type Skins struct {
	mojang *Mojang
	log    *slog.Logger

	mu     sync.Mutex
	choice map[string]string // player -> skin nick, lower case
	last   map[string]time.Time
}

// NewSkins builds the restorer. log may be nil.
func NewSkins(m *Mojang, log *slog.Logger) *Skins {
	if log == nil {
		log = slog.Default()
	}
	return &Skins{mojang: m, log: log, choice: map[string]string{}, last: map[string]time.Time{}}
}

// Resolve returns the skin properties a player should wear. own are those of
// the login profile (signed ones of premium players, nil otherwise). On any
// failure the result is own, possibly nil (default skin).
func (s *Skins) Resolve(ctx context.Context, player string, own []protocol.Property) []protocol.Property {
	key := strings.ToLower(player)
	s.mu.Lock()
	nick, chosen := s.choice[key]
	s.mu.Unlock()
	switch {
	case chosen:
	case len(own) > 0:
		return own
	default:
		nick = player
	}
	props, err := s.mojang.textures(ctx, nick, false)
	if err != nil {
		s.log.Warn("skin fetch failed", "skin", nick, "err", err)
	}
	if len(props) == 0 {
		return own
	}
	return props
}

// SkinResult is the outcome of /skin. Apply means the player's appearance must
// be replaced by Properties (nil is the default skin).
type SkinResult struct {
	Apply      bool
	Properties []protocol.Property
	Message    protocol.Text
}

func skinError(msg string) SkinResult { return SkinResult{Message: protocol.C("red", msg)} }

// Command runs "/skin <arg>" for a logged in player: a nick, "reset" or
// "atualizar".
func (s *Skins) Command(ctx context.Context, player string, own []protocol.Property, arg string) SkinResult {
	arg = strings.TrimSpace(arg)
	lower := strings.ToLower(arg)
	if lower != "reset" && lower != "atualizar" && !mcnet.ValidName(arg) {
		return skinError("Use /skin <nick>, /skin reset ou /skin atualizar")
	}
	key := strings.ToLower(player)
	if wait := s.cooldown(key); wait > 0 {
		return skinError("Aguarde " + (wait + time.Second - 1).Truncate(time.Second).String() + " para trocar de skin.")
	}
	if lower == "reset" {
		s.mu.Lock()
		delete(s.choice, key)
		s.mu.Unlock()
		return SkinResult{true, s.Resolve(ctx, player, own), protocol.C("green", "Skin restaurada.")}
	}
	nick := lower
	if lower == "atualizar" {
		s.mu.Lock()
		nick = s.choice[key]
		s.mu.Unlock()
		if nick == "" {
			nick = key
		}
	}
	props, err := s.mojang.textures(ctx, nick, lower == "atualizar")
	if err != nil {
		s.log.Warn("skin fetch failed", "skin", nick, "err", err)
		return skinError("Não foi possível consultar a Mojang agora. Tente mais tarde.")
	}
	if len(props) == 0 {
		return skinError("Não existe skin original para esse nick.")
	}
	if lower != "atualizar" {
		s.mu.Lock()
		s.choice[key] = nick
		s.mu.Unlock()
	}
	return SkinResult{true, props, protocol.C("green", "Skin alterada.")}
}

// cooldown returns the time left, or starts a new window and returns zero.
func (s *Skins) cooldown(player string) time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if wait := SkinCooldown - now.Sub(s.last[player]); wait > 0 {
		return wait
	}
	if len(s.last) >= cacheLimit {
		clear(s.last)
	}
	s.last[player] = now
	return 0
}
