package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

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
