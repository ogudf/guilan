package guilan_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

// A required pack: refusing or ignoring it gets the player kicked.
func TestRequirePack(t *testing.T) {
	for name, c := range map[string]struct {
		answer []int32
		kicked bool
	}{
		"accepted": {[]int32{protocol.PackAccepted, protocol.PackLoaded}, false},
		"declined": {[]int32{protocol.PackDeclined}, true},
		"failed":   {[]int32{protocol.PackAccepted, protocol.PackFailed}, true},
		"silent":   {nil, true},
	} {
		t.Run(name, func(t *testing.T) {
			h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0",
				Server: server.Options{PackTimeout: time.Second},
				Setup: func(s *server.Server) error {
					s.Hooks.EnterWorld = append(s.Hooks.EnterWorld, func(p *server.Player, _ *server.World) {
						p.RequirePack(protocol.ResourcePack{URL: "http://localhost/p.zip"}, protocol.T("sem pack"))
					})
					_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
					return err
				}})
			if err != nil {
				t.Fatal(err)
			}
			defer h.Stop(protocol.T("fim"), time.Second)
			bot, err := testbot.Dial(h.Addr(), testbot.Options{Name: "ana"})
			if err != nil {
				t.Fatal(err)
			}
			defer bot.Close()
			if err := bot.Spawned(); err != nil {
				t.Fatal(err)
			}
			for _, status := range c.answer {
				w := &protocol.Writer{}
				w.VarInt(0x21) // resource pack response, 1.17.1
				w.VarInt(status)
				if err := bot.Raw(w.B); err != nil {
					t.Fatal(err)
				}
			}
			err = bot.Wait(2*time.Second, func() bool { return bot.Kicked != "" })
			if kicked := bot.Kicked != ""; kicked != c.kicked {
				t.Fatalf("kicked %v (%q, %v), want %v", kicked, bot.Kicked, err, c.kicked)
			}
		})
	}
}
