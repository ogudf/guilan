package antibot

import (
	"fmt"
	"net/netip"
	"testing"
	"time"

	mcnet "github.com/ogudf/guilan/net"
)

type clock struct{ t time.Time }

func setup() (*Guard, *clock) {
	g, c := New(nil), &clock{time.Unix(1000, 0)}
	g.now = func() time.Time { return c.t }
	return g, c
}

func pub(i int) netip.Addr { return netip.AddrFrom4([4]byte{203, 0, byte(i >> 8), byte(i)}) }

func TestNormalPlayer(t *testing.T) {
	g, c := setup()
	ip := pub(1)
	for range 20 { // refreshing the list and rejoining now and then
		for range 2 {
			if g.Accept(ip).Action != mcnet.Allow {
				t.Fatal("refused connection")
			}
		}
		if g.Status(ip).Action != mcnet.Allow || g.LoginStart(ip, "Ana").Action != mcnet.Allow {
			t.Fatal("refused player")
		}
		g.Closed(ip)
		g.Closed(ip)
		c.t = c.t.Add(3 * time.Second)
	}
}

func TestFloodAndBan(t *testing.T) {
	g, c := setup()
	ip := pub(2)
	for range 100 {
		if g.Accept(ip).Action == mcnet.Allow {
			g.Closed(ip)
		}
	}
	if len(g.Stats().Blocked) != 1 {
		t.Fatal("not banned")
	}
	c.t = c.t.Add(11 * time.Minute)
	if g.Accept(ip).Action != mcnet.Allow {
		t.Fatal("ban did not expire")
	}
	for range 100 {
		if g.Accept(netip.MustParseAddr("127.0.0.1")).Action != mcnet.Allow {
			t.Fatal("localhost limited")
		}
	}
}

func TestAttackMode(t *testing.T) {
	g, c := setup()
	for i := range 40 {
		g.LoginStart(pub(100+i), fmt.Sprint("bot", i))
	}
	if !g.Stats().Attack {
		t.Fatal("attack mode off")
	}
	c.t = c.t.Add(5 * time.Second)
	ip := pub(9)
	if g.LoginStart(ip, "Ana").Action != mcnet.Deny {
		t.Fatal("joined without ping")
	}
	g.Status(ip)
	if g.LoginStart(ip, "Ana").Action != mcnet.Reconnect {
		t.Fatal("no reconnect")
	}
	if g.LoginStart(ip, "Ana").Action != mcnet.Allow || !g.NeedsVerification(ip) {
		t.Fatal("second join")
	}
	g.Verified(ip)
	if g.NeedsVerification(ip) {
		t.Fatal("still unverified")
	}
	c.t = c.t.Add(2 * time.Minute)
	if g.Stats().Attack {
		t.Fatal("attack mode stuck")
	}
}

func TestVerifierAndGate(t *testing.T) {
	var real, fake Verifier
	y, v := 200.0, 0.0
	r := real.Move(y)
	real.Move(y)
	for range 20 {
		v = (v - 0.08) * 0.98
		y += v
		r = real.Move(y)
	}
	if r != Passed {
		t.Fatal("real client:", r)
	}
	for range 20 {
		r = fake.Move(200)
		r = fake.Move(199.9)
	}
	if r != Failed {
		t.Fatal("bot:", r)
	}
	var g Gate
	g.Move(0, 0, 0)
	if g.Allows("spam") || !g.Allows("/login x") {
		t.Fatal("closed gate")
	}
	g.Move(1, 0, 0)
	if !g.Allows("oi") {
		t.Fatal("open gate")
	}
}

func TestDuplicateAndRegister(t *testing.T) {
	g, _ := setup()
	msg := "compre agora em spam.example"
	if !g.Chat(pub(1), "a", msg) || !g.Chat(pub(2), "b", msg) || g.Chat(pub(3), "c", msg) {
		t.Fatal("duplicate filter")
	}
	for range 10 {
		if !g.Chat(pub(4), "d", "gg") {
			t.Fatal("short message blocked")
		}
	}
	for range 3 {
		g.Register(pub(5))
	}
	if g.Register(pub(5)) {
		t.Fatal("registration limit")
	}
}
