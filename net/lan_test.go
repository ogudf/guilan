package mcnet

import "testing"

func TestLANMessage(t *testing.T) {
	if got, want := LANMessage("[red:oi]", 25565), "[MOTD]§coi[/MOTD][AD]25565[/AD]"; got != want {
		t.Fatalf("%q", got)
	}
}
