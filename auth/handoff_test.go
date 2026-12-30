package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/netip"
	"testing"
	"time"
)

// Uses the real local database; its rows are consumed or removed.
func TestHandOff(t *testing.T) {
	store := OpenStore(DefaultDB(), nil)
	defer store.Close()
	select {
	case <-store.Ready():
	case <-time.After(10 * time.Second):
		t.Skip("PostgreSQL unavailable")
	}
	var b [5]byte
	rand.Read(b[:])
	server, ctx := "zzT_"+hex.EncodeToString(b[:]), context.Background()
	defer store.db.Load().Where("server = ?", server).Delete(&Handoff{})
	ip, other := netip.MustParseAddr("10.0.0.1"), netip.MustParseAddr("10.0.0.2")
	if err := store.HandOff(ctx, server, "Ana", ip, true); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.TakeHandOff(ctx, server, "Ana", other); ok {
		t.Fatal("taken from another address")
	}
	if online, ok := store.TakeHandOff(ctx, server, "ANA", ip); !ok || !online {
		t.Fatal("not taken", online, ok)
	}
	if _, ok := store.TakeHandOff(ctx, server, "Ana", ip); ok {
		t.Fatal("taken twice")
	}
}

func TestHandOffWithoutDatabase(t *testing.T) {
	cfg := DefaultDB()
	cfg.Port = 1
	store := OpenStore(cfg, nil)
	defer store.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	ip := netip.MustParseAddr("10.0.0.1")
	if store.HandOff(ctx, "s", "Ana", ip, false) == nil {
		t.Fatal("recorded nowhere")
	}
	if _, ok := store.TakeHandOff(ctx, "s", "Ana", ip); ok {
		t.Fatal("found nowhere")
	}
}
