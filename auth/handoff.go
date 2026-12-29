package auth

import (
	"context"
	"net/netip"
	"strings"
	"time"

	"gorm.io/gorm/clause"
)

// handoffWindow is how long a transferred player has to arrive.
const handoffWindow = 30 * time.Second

// Handoff is a logged in player that one server process is sending to the one
// replacing it.
type Handoff struct {
	Server  string `gorm:"primaryKey"` // the listening address both use
	Nick    string `gorm:"primaryKey;size:16"`
	IP      string `gorm:"not null"`
	Online  bool   `gorm:"not null"`
	Expires time.Time
}

// HandOff records that nick, logged in from ip, is about to arrive at server.
func (s *Store) HandOff(ctx context.Context, server, nick string, ip netip.Addr, online bool) error {
	db, cancel, err := s.session(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	return db.Clauses(clause.OnConflict{UpdateAll: true}).Create(&Handoff{Server: server, Nick: strings.ToLower(nick),
		IP: ip.String(), Online: online, Expires: time.Now().Add(handoffWindow)}).Error
}

// TakeHandOff consumes the record of HandOff; ok is false without a live one.
func (s *Store) TakeHandOff(ctx context.Context, server, nick string, ip netip.Addr) (online, ok bool) {
	db, cancel, err := s.session(ctx)
	if err != nil {
		return false, false
	}
	defer cancel()
	var taken []Handoff
	res := db.Clauses(clause.Returning{}).
		Where("server = ? AND nick = ? AND ip = ? AND expires > ?", server, strings.ToLower(nick), ip.String(), time.Now()).
		Delete(&taken)
	if res.Error != nil || len(taken) != 1 {
		return false, false
	}
	return taken[0].Online, true
}
