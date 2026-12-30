// Command guilan is the smallest server built on the guilan: one flat world, one
// command and, for the nick given with -admin, the building tools.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/antibot"
	"github.com/ogudf/guilan/anticheat"
	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/edit"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/tablist"
	"github.com/ogudf/guilan/world"
)

func main() {
	addr := flag.String("addr", ":25565", "endereço TCP")
	admin := flag.String("admin", "", "nick que pode usar /build (sem senha aqui: só para testes)")
	flag.Parse()
	h, err := guilan.Start(guilan.Config{Addr: *addr, Setup: setup,
		Build:      &edit.Options{IsAdmin: func(p *server.Player) bool { return strings.EqualFold(p.Name(), *admin) }},
		Containers: true, Drops: true,
		AntiCheat: anticheat.DefaultConfig, AntiBot: antibot.DefaultConfig})
	if err != nil {
		slog.Error("start", "err", err)
		os.Exit(1)
	}
	slog.Info("listening", "addr", h.Addr())
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	server.Console(ctx, func() *server.Server { return h.Server }, os.Stdin, os.Stdout)
	h.Stop(protocol.T("Servidor desligado."), 5*time.Second)
}

// setup is the whole game.
func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	s.Hooks.Join = append(s.Hooks.Join, kit)
	s.Commands.Register(server.Command{Name: "ola", Help: "Cumprimenta", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			c.Player.Message(protocol.T("Olá, " + c.Player.Name() + "!"))
		}
	}})
	return nil
}

// kit starts players in survival with something to try the containers with.
func kit(p *server.Player) {
	p.Do(func() {
		p.SetGameMode(protocol.Creative)
		for i, it := range []struct {
			name  string
			count int
		}{{"chest", 8}, {"furnace", 2}, {"blast_furnace", 2}, {"smoker", 2}, {"hopper", 8}, {"coal", 64}, {"raw_iron", 64},
			{"beef", 64}, {"cherry_planks", 64}} {
			p.Inventory().Set(server.SlotHotbar+i, protocol.Stack(mcdata.ItemID(it.name), it.count))
		}
		p.Inventory().Set(server.SlotMain, protocol.Stack(mcdata.ItemID(data.ItemIronPickaxe), 1))
	})
}
