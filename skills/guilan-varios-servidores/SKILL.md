---
name: guilan-varios-servidores
description: Rede com hub e vários jogos no mesmo processo Guilan (guilan.Group), sem BungeeCord nem Velocity e sem o jogador reconectar. Use ao separar lobby e jogos, criar comandos /hub e /arena ou um servidor de login.
---

# Vários servidores num processo

Um `guilan.Group` junta servidores. Cada um tem porta, `Setup`, hooks e comandos próprios. O jogador passa de um para outro sem reconectar.

```go
func servidor(g *guilan.Group, nome, addr string, setup func(*server.Server) error, links ...guilan.Link) (*guilan.Host, error) {
	return guilan.Start(guilan.Config{
		Addr: addr, Group: g, Name: nome, Links: links,
		Fallback: "hub", // destino se este for desligado com o processo de pé
		Setup:    setup,
	})
}

func jogo(nome string) func(*server.Server) error {
	return func(s *server.Server) error {
		if _, err := s.NewWorld(nome, world.NewFlat(16, 64)); err != nil {
			return err
		}
		tablist.Attach(s, tablist.Options{}) // cada servidor cuida da sua lista
		s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
			if p.Moved() {
				p.Message(protocol.T("Você chegou a " + nome))
			}
		}))
		return nil
	}
}

func subirRede() (*guilan.Group, []*guilan.Host, error) {
	g := guilan.NewGroup()
	hub, err := servidor(g, "hub", ":25565", jogo("hub"),
		guilan.Link{Command: "arena", Help: "Vai para a arena", To: "arena"})
	if err != nil {
		return nil, nil, err
	}
	arena, err := servidor(g, "arena", "127.0.0.1:25566", jogo("arena"),
		guilan.Link{Command: "hub", Help: "Volta ao hub", To: "hub", Notice: "Use /hub para voltar."})
	if err != nil {
		hub.Stop(protocol.T("Erro ao iniciar."), time.Second)
		return nil, nil, err
	}
	return g, []*guilan.Host{hub, arena}, nil
}

func desligarRede(g *guilan.Group, hosts []*guilan.Host) {
	g.Shutdown() // primeiro: ninguém é remanejado
	for _, h := range hosts {
		h.Stop(protocol.T("Servidor desligado."), 5*time.Second)
	}
	g.Close(5 * time.Second) // por último
}

// Por um NPC ou menu, na goroutine do mundo do jogador.
func mandar(p *server.Player, destino *guilan.Host) {
	if err := p.MoveTo(destino.Server); err != nil {
		p.Message(protocol.C("red", "Não foi possível entrar agora."))
	}
}
```

## Regras

- Inventário, `Value`, efeitos e vida **não** atravessam. Persista o que importar (`guilan-salvar-dados`).
- Nicks são únicos no grupo inteiro.
- `Link.Allow` pode recusar a passagem e deve dizer o porquê ao jogador.
- No console, `/arena <comando>` roda o comando lá.
- `g.Host("arena")` devolve um servidor pelo nome: útil para mostrar `len(g.Host("arena").Server.Players())` num menu.
- Deixe só o hub público; os outros em `127.0.0.1`, para ninguém entrar direto.
- Cada `Config` tem suas proteções: configure contas e antibot no servidor por onde se entra.
- Login centralizado: `LoginServer` (nome do servidor de login) nos demais e `LoginHome` nele.

## Grupo ou mundos?

| Situação | Use |
|---|---|
| lobby e um ou dois jogos simples | um servidor, vários mundos |
| muitas salas do mesmo jogo | `rooms` |
| jogos com comandos e hooks que conflitam | `Group` |
| máquinas diferentes | processos separados e `p.RedirectTo(host, porta, aviso)` (clientes 1.20.5+) |
