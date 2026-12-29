package server

import (
	"net/netip"
	"slices"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

type barLink struct{ got []protocol.BossBarAction }

func (l *barLink) Send(pk protocol.Packet) bool {
	if b, ok := pk.(*protocol.BossBar); ok {
		l.got = append(l.got, b.Action)
	}
	return true
}
func (l *barLink) Kick(protocol.Text) {}
func (l *barLink) IP() netip.Addr     { return netip.Addr{} }
func (l *barLink) Protocol() int32    { return 0 }

func TestBossBar(t *testing.T) {
	l := &barLink{}
	p := &Player{sess: l}
	b := NewBossBar(protocol.T("a"), BarRed)
	b.Add(p)
	b.Add(p)
	b.SetTitle(protocol.T("a"))
	b.SetTitle(protocol.T("b"))
	b.SetProgress(2) // clamps to the current 1
	b.SetProgress(0.5)
	b.SetColor(BarBlue)
	b.SetStyle(BarNotched10)
	b.SetFlags(BarFog)
	b.RemoveAll()
	b.SetProgress(1)
	want := []protocol.BossBarAction{protocol.BossAdd, protocol.BossTitle, protocol.BossHealth,
		protocol.BossStyle, protocol.BossStyle, protocol.BossFlags, protocol.BossRemove}
	if !slices.Equal(l.got, want) {
		t.Fatalf("got %v, want %v", l.got, want)
	}

	b.Add(p)
	p.Closed()
	p.dropBossBars()
	b.Add(p)
	if b.Has(p) || len(b.Viewers()) != 0 {
		t.Fatal("disconnected player kept")
	}
}
