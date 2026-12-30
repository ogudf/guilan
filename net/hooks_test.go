package mcnet

import (
	"context"
	"errors"
	"net/netip"
	"testing"
)

func TestKickError(t *testing.T) {
	var k *KickError
	if err := Kick("fora"); !errors.As(err, &k) || err.Error() != "fora" || k.Reason.Color != "red" {
		t.Fatal(err)
	}
}

func TestOfflineAndNopGuard(t *testing.T) {
	ctx, ip := context.Background(), netip.Addr{}
	if online, err := (Offline{}).Begin(ctx, "a", ip); online || err != nil {
		t.Fatal(online, err)
	}
	if _, err := (Offline{}).Verify(ctx, "a", "h", ip); err == nil {
		t.Fatal("verified offline")
	}
	var g Guard = NopGuard{}
	g.Joined(nil)
	g.Closed(ip)
	for _, v := range []Verdict{g.Accept(ip), g.Status(ip), g.LoginStart(ip, "a")} {
		if v.Action != Allow {
			t.Fatal(v)
		}
	}
}
