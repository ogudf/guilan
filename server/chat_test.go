package server

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestChatPacket(t *testing.T) {
	_, w := stopped(t, Options{})
	from, _ := add(w, "Ana")
	to, l := add(w, "Bia")
	system := func(msg string) bool {
		_, ok := to.chatPacket(from, msg).(*protocol.Chat)
		return ok
	}
	if !system("oi") {
		t.Fatal("sender not in the list yet")
	}
	entry := []protocol.PlayerInfoEntry{{UUID: from.uuid}}
	to.trackList(&protocol.PlayerInfo{Action: protocol.InfoAdd, Entries: entry})
	if pk, ok := to.chatPacket(from, "oi").(*protocol.PlayerChat); !ok || pk.Sender != from.uuid {
		t.Fatal("want player chat")
	}
	if !system("veja http://a.com") {
		t.Fatal("a link needs a system message")
	}
	l.protocol = 758
	if !system("oi") {
		t.Fatal("1.18 has no player chat")
	}
	l.protocol = 767
	to.trackList(&protocol.PlayerInfo{Action: protocol.InfoRemove, Entries: entry})
	if !system("oi") {
		t.Fatal("removed from the list")
	}
}
