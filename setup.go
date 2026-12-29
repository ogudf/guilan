package guilan

import (
	"errors"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"github.com/ogudf/guilan/auth"
	"github.com/ogudf/guilan/server"
)

// OpenDatabase connects a game that cannot run without its database, creating
// it if missing, and gives up after wait. close ends the connection.
func OpenDatabase(cfg auth.DBConfig, wait time.Duration, log *slog.Logger) (db *gorm.DB, close func(), err error) {
	if log == nil {
		log = slog.Default()
	}
	s := auth.OpenStore(cfg, log)
	select {
	case <-s.Ready():
		return s.DB(), s.Close, nil
	case <-time.After(wait):
		s.Close()
		return nil, nil, errors.New("guilan: o PostgreSQL não respondeu")
	}
}

// LinksTo makes a link to each named server of the Group, with the command of
// the same name. allow may be nil.
func LinksTo(allow func(*server.Player) bool, names ...string) (links []Link) {
	for _, n := range names {
		links = append(links, Link{Command: n, Help: "Vai para " + n, To: n, Allow: allow})
	}
	return links
}
