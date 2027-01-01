package moderation_test

import (
	"context"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/moderation"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

func TestPunishAPI(t *testing.T) {
	var saved []moderation.PunishRow
	roles := moderation.New(moderation.Config{Save: func(r moderation.PunishRow) { saved = append(saved, r) }})
	for _, off := range []bool{false, true} {
		if off {
			roles = moderation.New(moderation.Config{})
		}
		h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Roles: roles, NoModeration: off, NoBuild: off,
			Setup: func(s *server.Server) error {
				_, err := s.NewWorld("spawn", world.NewFlat(8, 64))
				return err
			}})
		if err != nil {
			t.Fatal(err)
		}
		defer h.Stop(protocol.T("fim"), 3*time.Second)
		if off {
			if _, err := roles.Punish(moderation.KindBan, "ana", "x", "jogo", 0); err != moderation.ErrDisabled || h.Build != nil {
				t.Fatal("not off", err)
			}
			continue
		}
		roles.Punish(moderation.KindBan, "Ana", "um", "jogo", time.Hour)
		roles.Punish(moderation.KindBan, "ana", "dois", "jogo", 0)
		if r, ok := roles.Active(moderation.KindBan, "ANA"); !ok || r.Reason != "dois" {
			t.Fatal("active", r, ok)
		}
		if !roles.Revoke(moderation.KindBan, "ana", "jogo") {
			t.Fatal("revoke")
		}
		rows, err := roles.History(context.Background(), "ana")
		if err != nil || len(rows) != 2 || rows[0].RevokedAt == nil || rows[1].RevokedAt == nil || len(saved) != 4 {
			t.Fatal(err, rows, len(saved))
		}
		roles.Load(moderation.PunishRow{Nick: "Bia", Kind: moderation.KindMute, CreatedAt: time.Now()})
		if _, ok := roles.Active(moderation.KindMute, "bia"); !ok {
			t.Fatal("load")
		}
	}
}
