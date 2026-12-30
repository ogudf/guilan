package auth

import (
	"context"
	"net/netip"
	"testing"
	"time"
)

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
