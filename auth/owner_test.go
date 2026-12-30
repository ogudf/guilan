package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/netip"
	"strings"
	"testing"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	"golang.org/x/crypto/bcrypt"
)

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
