package moderation_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/moderation"
	"github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/v755"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

func TestRanks(t *testing.T) {
	m := moderation.New(moderation.Config{Operators: func() []string { return []string{"Dono"} }})
	if err := m.SetRole(context.Background(), "Ana", moderation.RoleAdmin, "console"); err != nil {
		t.Fatal(err)
	}
	m.SetRole(context.Background(), "bia", moderation.RoleMod, "console")
	for name, want := range map[string]moderation.Rank{"dono": moderation.Admin, "ANA": moderation.Admin, "Bia": moderation.Mod, "cid": moderation.Player} {
		if got := m.Rank(name); got != want {
			t.Error(name, got, want)
		}
	}
	if !m.IsAdmin(nil) || !m.IsStaff(nil) {
		t.Error("the console has every power")
	}
}

// Every command is listed to, and runs for, only who may use it, and the list
// follows role changes. No database: roles live in memory.
func TestCommandsByRole(t *testing.T) {
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) error {
		_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("fim"), 3*time.Second)
	b, err := testbot.Dial(h.Addr(), testbot.Options{Name: "Bia"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if err := b.Spawned(); err != nil {
		t.Fatal(err)
	}
	mod := []string{"banir", "desbanir", "kick", "warn", "mutar", "desmutar", "historico"}
	admin := []string{"setmod"}
	// listed waits until the client's list has the names and none of the others.
	listed := func(what string, has, lacks []string) {
		t.Helper()
		var last string
		ok := b.Wait(10*time.Second, func() bool {
			last = b.Declared
			find := func(n string) bool { return strings.Contains(last, string(rune(len(n)))+n) }
			for _, n := range has {
				if !find(n) {
					return false
				}
			}
			for _, n := range lacks {
				if find(n) {
					return false
				}
			}
			return true
		})
		if ok != nil {
			t.Fatalf("%s: wrong command list %q", what, last)
		}
	}
	said := func(text string) {
		t.Helper()
		if err := b.Wait(10*time.Second, func() bool {
			found := false
			for _, m := range b.Messages {
				found = found || strings.Contains(m, text)
			}
			b.Messages = nil
			return found
		}); err != nil {
			t.Fatal("never said", text)
		}
	}
	console := func(line string) {
		done := make(chan string, 4)
		h.Server.Execute(line, func(t protocol.Text) { done <- t.Plain() })
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("no reply:", line)
		}
	}
	all := append(append([]string{}, mod...), append(admin, "setadmin")...)
	listed("player", []string{"ajuda"}, all)
	for _, line := range []string{"/kick Ana", "/setmod Ana", "/setadmin Bia"} {
		b.Chat(line)
		said("Comando desconhecido")
	}
	console("setmod Bia")
	listed("mod", mod, append(admin, "setadmin"))
	b.Chat("/setmod Ana")
	said("Comando desconhecido")
	b.Chat("/banir Cid teste")
	said("banido")

	console("setadmin Bia")
	listed("admin", append(append([]string{}, mod...), admin...), []string{"setadmin"})
	b.Chat("/setadmin Ana")
	said("Comando desconhecido")
	b.Chat("/setmod Ana")
	said("Ana agora é mod")
	if h.Roles.Rank("ana") != moderation.Mod {
		t.Error("role not set")
	}

	console("setadmin Bia remover")
	listed("demoted", nil, all)

	// The console's ban is refused at the door and only it may lift it.
	console("banir Eva motivo")
	if e, err := testbot.Dial(h.Addr(), testbot.Options{Name: "Eva"}); e != nil {
		defer e.Close()
		if e.Wait(5*time.Second, func() bool { return strings.Contains(e.Kicked, "motivo") }) != nil && !strings.Contains(e.Kicked, "motivo") {
			t.Error("banned player not refused:", e.Kicked, err)
		}
	}
}
