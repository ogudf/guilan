package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

const fakeID = "0123456789abcdef0123456789abcdef"

type fake struct {
	*httptest.Server
	down    atomic.Bool
	lookups atomic.Int32
	extra   atomic.Value // another premium name
}

// newFake knows one premium account, "Premium", whose session hash is "good".
func newFake(t *testing.T) (*fake, *Mojang) {
	f := &fake{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.down.Load() {
			w.WriteHeader(500)
			return
		}
		profile := `{"id":"` + fakeID + `","name":"Premium","properties":[{"name":"textures","value":"dmFsdWU=","signature":"c2ln"}]}`
		switch {
		case strings.HasPrefix(r.URL.Path, "/name/"):
			f.lookups.Add(1)
			if extra, _ := f.extra.Load().(string); extra != "" && strings.EqualFold(r.URL.Path, "/name/"+extra) {
				w.Write([]byte(strings.Replace(profile, `"Premium"`, `"`+extra+`"`, 1)))
			} else if strings.EqualFold(r.URL.Path, "/name/premium") {
				w.Write([]byte(profile))
			} else {
				w.WriteHeader(404)
			}
		case r.URL.Path == "/session/minecraft/hasJoined":
			if r.URL.Query().Get("serverId") == "good" {
				w.Write([]byte(profile))
			} else {
				w.WriteHeader(204)
			}
		case r.URL.Path == "/session/minecraft/profile/"+fakeID:
			w.Write([]byte(profile))
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(f.Close)
	return f, NewMojang(MojangConfig{ProfileURLs: []string{f.URL + "/name/"}, SessionURL: f.URL})
}

func TestHybrid(t *testing.T) {
	f, m := newFake(t)
	a, ctx, ip := NewAuthenticator(m, nil, nil), context.Background(), netip.Addr{}

	if on, err := a.Begin(ctx, "premium", ip); err != nil || !on {
		t.Fatal("premium", on, err)
	}
	if on, err := a.Begin(ctx, "someone", ip); err != nil || on {
		t.Fatal("offline", on, err)
	}
	p, err := a.Verify(ctx, "premium", "good", ip)
	if err != nil || p.Name != "Premium" || !p.Online || len(p.Properties) != 1 {
		t.Fatal(p, err)
	}
	if _, err := a.Verify(ctx, "premium", "bad", ip); err == nil {
		t.Fatal("unauthenticated accepted")
	}

	f.down.Store(true)
	if _, err := a.Begin(ctx, "unknown", ip); err == nil {
		t.Fatal("outage let an unverified name in")
	}
	// Later: premium stays premium, an expired negative is refused.
	m.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if on, err := a.Begin(ctx, "PREMIUM", ip); err != nil || !on {
		t.Fatal("stale premium", on, err)
	}
	if _, err := a.Begin(ctx, "someone", ip); err == nil {
		t.Fatal("stale negative trusted")
	}
	if _, err := a.Verify(ctx, "premium", "good", ip); err == nil {
		t.Fatal("verified during outage")
	}
}

func TestSkins(t *testing.T) {
	f, m := newFake(t)
	s, ctx := NewSkins(m, nil), context.Background()
	if got := s.Resolve(ctx, "someone", nil); got != nil {
		t.Fatal(got)
	}
	r := s.Command(ctx, "someone", nil, "Premium")
	if !r.Apply || len(r.Properties) != 1 || r.Properties[0].Signature != "c2ln" {
		t.Fatal(r)
	}
	if r := s.Command(ctx, "someone", nil, "reset"); r.Apply {
		t.Fatal("cooldown ignored")
	}
	f.down.Store(true)
	if got := s.Resolve(ctx, "Someone", nil); len(got) != 1 {
		t.Fatal("choice lost", got)
	}
	if r := s.Command(ctx, "other", nil, "nobody"); r.Apply {
		t.Fatal(r)
	}
	clear(s.last)
	if r := s.Command(ctx, "someone", nil, "reset"); !r.Apply || r.Properties != nil {
		t.Fatal(r)
	}
}

// TestAccounts uses the real local database and removes its rows.
func TestAccounts(t *testing.T) {
	store := OpenStore(DefaultDB(), nil)
	defer store.Close()
	select {
	case <-store.Ready():
	case <-time.After(10 * time.Second):
		t.Skip("PostgreSQL unavailable")
	}
	var b [5]byte
	rand.Read(b[:])
	nick := "zzT_" + hex.EncodeToString(b[:])
	defer func() {
		if err := store.db.Load().Where("nick = ?", strings.ToLower(nick)).Delete(&Account{}).Error; err != nil {
			t.Error(err)
		}
	}()
	_, m := newFake(t)
	a := NewAccounts(store, m, nil)
	a.cost = bcrypt.MinCost
	ctx := context.Background()

	g := a.Gate(nick)
	if !strings.Contains(g.Prompt(ctx).Plain(), "/registrar") {
		t.Fatal("prompt")
	}
	if r := g.Command(ctx, "/registrar segredo1 segredo2"); r.Authenticated {
		t.Fatal("mismatch accepted")
	}
	if r := g.Command(ctx, "/registrar segredo1 segredo1"); !r.Authenticated {
		t.Fatal(r.Message.Plain())
	}
	if err := store.create(ctx, strings.ToUpper(nick), "x"); !errors.Is(err, ErrExists) {
		t.Fatal("duplicate:", err)
	}
	acc, _, err := store.account(ctx, nick)
	h := acc.Hash
	if err != nil || strings.Contains(h, "segredo1") || bcrypt.CompareHashAndPassword([]byte(h), []byte("segredo1")) != nil {
		t.Fatal("hash", err)
	}

	g = a.Gate(strings.ToUpper(nick))
	if !strings.Contains(g.Prompt(ctx).Plain(), "/login") {
		t.Fatal("prompt")
	}
	if r := g.Command(ctx, "/login segredo1"); !r.Authenticated {
		t.Fatal(r.Message.Plain())
	}
	g = a.Gate(nick)
	for i := 1; i <= MaxAttempts; i++ {
		if r := g.Command(ctx, "/login errada"); r.Authenticated || r.Kick != (i == MaxAttempts) {
			t.Fatal(i, r)
		}
	}
	if r := g.Command(ctx, "/login segredo1"); r.Authenticated || !r.Kick {
		t.Fatal("accepted after too many attempts")
	}
}

func TestDatabaseDown(t *testing.T) {
	cfg := DefaultDB()
	cfg.Port = 1
	store := OpenStore(cfg, nil)
	defer store.Close()
	g := NewAccounts(store, NewMojang(MojangConfig{ProfileURLs: []string{"http://127.0.0.1:1/"}}), nil).Gate("someone")
	if r := g.Command(context.Background(), "/login segredo1"); r.Authenticated || r.Kick {
		t.Fatal(r)
	}
}

func TestPremiumPassword(t *testing.T) {
	store := OpenStore(DefaultDB(), nil)
	defer store.Close()
	select {
	case <-store.Ready():
	case <-time.After(10 * time.Second):
		t.Skip("PostgreSQL unavailable")
	}
	var b [5]byte
	rand.Read(b[:])
	nick := "zzP_" + hex.EncodeToString(b[:])
	defer func() {
		if err := store.db.Load().Where("nick = ?", strings.ToLower(nick)).Delete(&Account{}).Error; err != nil {
			t.Error(err)
		}
	}()
	f, m := newFake(t)
	f.extra.Store(nick)
	a, au := NewAccounts(store, m, nil), NewAuthenticator(m, store, nil)
	a.cost = bcrypt.MinCost
	ctx, ip := context.Background(), netip.MustParseAddr("192.0.2.1")
	id, _ := protocol.ParseUUID(fakeID)
	owner := mcnet.Profile{Name: nick, UUID: id, Online: true}
	begin := func(ip netip.Addr, hint protocol.UUID) bool {
		t.Helper()
		on, err := au.BeginUUID(ctx, nick, ip, hint)
		if err != nil {
			t.Fatal(err)
		}
		return on
	}

	// Before the owner ever played here, a non premium client gets in.
	offline := protocol.OfflineUUID(nick)
	if begin(ip, offline) {
		t.Fatal("unseen original forced online")
	}
	if !begin(ip, protocol.UUID{}) || begin(ip, protocol.UUID{}) {
		t.Fatal("unseen original without UUID: no fallback")
	}
	if !strings.Contains(a.Gate(nick).Prompt(ctx).Plain(), "/registrar") {
		t.Fatal("unseen original cannot register")
	}
	defer store.db.Load().Where("nick = ?", strings.ToLower(nick)).Delete(&Original{})
	if err := store.markSeen(ctx, nick, fakeID); err != nil {
		t.Fatal(err)
	}

	// No password: always online, and offline commands get nowhere, even
	// over an account made before the nick became original.
	old, _ := bcrypt.GenerateFromPassword([]byte("antiga1"), bcrypt.MinCost)
	if err := store.create(ctx, nick, string(old)); err != nil {
		t.Fatal(err)
	}
	if !begin(ip, protocol.UUID{}) || !begin(ip, protocol.UUID{}) {
		t.Fatal("offline without password")
	}
	for _, line := range []string{"/login antiga1", "/registrar roubo12 roubo12"} {
		if r := a.Gate(nick).Command(ctx, line); r.Authenticated {
			t.Fatal("accepted", line)
		}
	}
	if inv, err := a.Invite(ctx, owner); err != nil || !inv {
		t.Fatal("invite", inv, err)
	}
	fakeOwner := owner
	fakeOwner.Online = false
	if r := a.Owner(ctx, fakeOwner, "/registrar segredo1 segredo1"); r.Registered {
		t.Fatal("unverified registration")
	}
	if r := a.Owner(ctx, owner, "/senha segredo1 segredo1"); r.Registered {
		t.Fatal("/senha without account")
	}
	if r := a.Owner(ctx, owner, "/registrar segredo1 segredo1"); !r.Registered {
		t.Fatal(r.Message.Plain())
	}
	if inv, _ := a.Invite(ctx, owner); inv {
		t.Fatal("still invited")
	}

	// Reconnect fallback: same IP only, within the window, one use.
	other := netip.MustParseAddr("192.0.2.2")
	if !begin(ip, protocol.UUID{}) || !begin(other, protocol.UUID{}) {
		t.Fatal("first try must be online")
	}
	if begin(ip, protocol.UUID{}) {
		t.Fatal("no fallback")
	}
	if !begin(ip, protocol.UUID{}) {
		t.Fatal("fallback reused")
	}
	m.now = func() time.Time { return time.Now().Add(2 * FallbackWindow) }
	if !begin(ip, protocol.UUID{}) {
		t.Fatal("expired fallback")
	}
	if _, err := au.Verify(ctx, nick, "bad", ip); err == nil || !strings.Contains(err.Error(), "reconecte") {
		t.Fatal(err)
	}
	// UUID hint.
	if begin(other, protocol.OfflineUUID(nick)) {
		t.Fatal("offline hint")
	}
	fresh := netip.MustParseAddr("192.0.2.3")
	if !begin(fresh, id) {
		t.Fatal("premium hint")
	}

	p, err := au.OfflineProfile(ctx, strings.ToLower(nick), ip)
	if err != nil || p.Online || p.UUID != id || p.Name != nick || len(p.Properties) != 1 {
		t.Fatal(p, err)
	}
	if r := a.Gate(nick).Command(ctx, "/login segredo1"); !r.Authenticated {
		t.Fatal(r.Message.Plain())
	}
	if r := a.Owner(ctx, owner, "/senha segredo2 segredo2"); !r.Registered {
		t.Fatal(r.Message.Plain())
	}
	if r := a.Gate(nick).Command(ctx, "/login segredo1"); r.Authenticated {
		t.Fatal("old password")
	}
	if r := a.Gate(nick).Command(ctx, "/login segredo2"); !r.Authenticated {
		t.Fatal("new password")
	}
}
