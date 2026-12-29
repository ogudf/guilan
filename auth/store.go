package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// DBConfig locates the PostgreSQL database.
type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

// DefaultDB is the local database of the project.
func DefaultDB() DBConfig {
	return DBConfig{Host: "localhost", Port: 5432, User: "pguser", Password: "pgpass", Database: "pvps"}
}

func (c DBConfig) dsn(database string) string {
	u := url.URL{Scheme: "postgres", User: url.UserPassword(c.User, c.Password),
		Host: net.JoinHostPort(c.Host, strconv.Itoa(c.Port)), Path: "/" + database,
		RawQuery: "connect_timeout=5"}
	return u.String()
}

// Account is a saved login. PremiumID is the Mojang UUID
// (32 hex digits) of the verified owner who created the account of an original
// nick; it is empty for non premium accounts.
type Account struct {
	ID        uint      `gorm:"primaryKey"`
	Nick      string    `gorm:"column:nick;size:16;not null;uniqueIndex"` // lower case
	Hash      string    `gorm:"column:hash;size:100;not null"`            // bcrypt
	PremiumID string    `gorm:"column:premium_id;size:32;not null;default:''"`
	CreatedAt time.Time `gorm:"column:criado_em;not null"`
}

// TableName implements gorm's Tabler.
func (Account) TableName() string { return "accounts" }

// Original records that the Mojang verified owner of a nick has played here;
// from then on the nick is protected.
type Original struct {
	Nick      string    `gorm:"column:nick;size:16;primaryKey"` // lower case
	PremiumID string    `gorm:"column:premium_id;size:32;not null"`
	CreatedAt time.Time `gorm:"column:criado_em;not null"`
}

// TableName implements gorm's Tabler.
func (Original) TableName() string { return "originals" }

var (
	// ErrUnavailable means the database cannot be reached right now.
	ErrUnavailable = errors.New("auth: database unavailable")
	// ErrExists means the nick is already registered.
	ErrExists = errors.New("auth: account already exists")
)

const queryTimeout = 5 * time.Second

// Store keeps the accounts. It connects in the background, retrying with
// backoff, so the server starts even without PostgreSQL.
type Store struct {
	cfg    DBConfig
	log    *slog.Logger
	db     atomic.Pointer[gorm.DB]
	ready  chan struct{}
	cancel context.CancelFunc
	done   sync.WaitGroup
}

// OpenStore starts connecting. log may be nil.
func OpenStore(cfg DBConfig, log *slog.Logger) *Store {
	if log == nil {
		log = slog.Default()
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &Store{cfg: cfg, log: log, ready: make(chan struct{}), cancel: cancel}
	s.done.Add(1)
	go s.connectLoop(ctx)
	return s
}

// Ready is closed once the database and table exist.
func (s *Store) Ready() <-chan struct{} { return s.ready }

// DB is the connection pool, nil until Ready.
func (s *Store) DB() *gorm.DB { return s.db.Load() }

// Close stops connecting and closes the pool.
func (s *Store) Close() {
	s.cancel()
	s.done.Wait()
	if db := s.db.Swap(nil); db != nil {
		closeDB(db)
	}
}

func closeDB(db *gorm.DB) {
	if sq, err := db.DB(); err == nil {
		sq.Close()
	}
}

func (s *Store) connectLoop(ctx context.Context) {
	defer s.done.Done()
	for wait := time.Second; ; wait = min(wait*2, 30*time.Second) {
		db, err := s.connect(ctx)
		if err == nil {
			s.db.Store(db)
			close(s.ready)
			s.log.Info("database ready", "database", s.cfg.Database)
			return
		}
		if ctx.Err() != nil {
			return
		}
		s.log.Warn("database unavailable, retrying", "err", err, "in", wait)
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return
		}
	}
}

func (s *Store) connect(ctx context.Context) (db *gorm.DB, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("auth: panic connecting: %v\n%s", r, debug.Stack())
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := ensureDatabase(ctx, s.cfg); err != nil {
		return nil, err
	}
	// The logger is silent because logged SQL would contain password hashes.
	db, err = gorm.Open(postgres.Open(s.cfg.dsn(s.cfg.Database)), &gorm.Config{Logger: logger.Discard, TranslateError: true})
	if err != nil {
		return nil, err
	}
	sq, err := db.DB()
	if err != nil {
		return nil, err
	}
	sq.SetMaxOpenConns(8)
	sq.SetConnMaxIdleTime(time.Minute)
	if err := db.WithContext(ctx).AutoMigrate(&Account{}, &Original{}, &Handoff{}); err != nil {
		sq.Close()
		return nil, err
	}
	return db, nil
}

// ensureDatabase creates the database if it does not exist.
func ensureDatabase(ctx context.Context, cfg DBConfig) error {
	c, err := pgx.Connect(ctx, cfg.dsn(cfg.Database))
	if err == nil {
		return c.Close(ctx)
	}
	var pe *pgconn.PgError
	if !errors.As(err, &pe) || pe.Code != "3D000" { // invalid_catalog_name
		return err
	}
	c, err = pgx.Connect(ctx, cfg.dsn("postgres"))
	if err != nil {
		return err
	}
	defer c.Close(ctx)
	_, err = c.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{cfg.Database}.Sanitize())
	if errors.As(err, &pe) && (pe.Code == "42P04" || pe.Code == "23505") { // created meanwhile
		return nil
	}
	return err
}

func (s *Store) session(ctx context.Context) (*gorm.DB, context.CancelFunc, error) {
	db := s.db.Load()
	if db == nil {
		return nil, nil, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	return db.WithContext(ctx), cancel, nil
}

// account returns the row of nick.
func (s *Store) account(ctx context.Context, nick string) (Account, bool, error) {
	db, cancel, err := s.session(ctx)
	if err != nil {
		return Account{}, false, err
	}
	defer cancel()
	var a []Account
	if err := db.Where("nick = ?", strings.ToLower(nick)).Limit(1).Find(&a).Error; err != nil {
		return Account{}, false, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if len(a) == 0 {
		return Account{}, false, nil
	}
	return a[0], true, nil
}

func (s *Store) create(ctx context.Context, nick, hash string) error {
	db, cancel, err := s.session(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	err = db.Create(&Account{Nick: strings.ToLower(nick), Hash: hash}).Error
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrExists
	}
	return fmt.Errorf("%w: %v", ErrUnavailable, err)
}

// saveOwner creates or replaces the account of an original nick. Only call it
// for a Mojang verified owner: it overrides whatever was there.
func (s *Store) saveOwner(ctx context.Context, nick, hash, premiumID string) error {
	db, cancel, err := s.session(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	err = db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "nick"}},
		DoUpdates: clause.AssignmentColumns([]string{"hash", "premium_id"}),
	}).Create(&Account{Nick: strings.ToLower(nick), Hash: hash, PremiumID: premiumID}).Error
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

// seen reports whether the owner premiumID of nick has played here, either
// recorded on entry or by having set a password.
func (s *Store) seen(ctx context.Context, nick, premiumID string) (bool, error) {
	db, cancel, err := s.session(ctx)
	if err != nil {
		return false, err
	}
	defer cancel()
	nick = strings.ToLower(nick)
	for _, model := range []any{&Original{}, &Account{}} {
		var n int64
		if err := db.Model(model).Where("nick = ? AND premium_id = ?", nick, premiumID).Count(&n).Error; err != nil {
			return false, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		if n > 0 {
			return true, nil
		}
	}
	return false, nil
}

// markSeen records a verified entry of the owner of nick.
func (s *Store) markSeen(ctx context.Context, nick, premiumID string) error {
	db, cancel, err := s.session(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "nick"}},
		DoUpdates: clause.AssignmentColumns([]string{"premium_id"}),
	}).Create(&Original{Nick: strings.ToLower(nick), PremiumID: premiumID}).Error
}
