# 2. Vários servidores num processo

Um `guilan.Group` junta servidores, cada um com porta, configuração, hooks e comandos próprios. O jogador passa de um para outro **sem reconectar**.

## Hub e jogo

```go
func servidor(g *guilan.Group, nome, addr string, links ...guilan.Link) (*guilan.Host, error) {
	return guilan.Start(guilan.Config{
		Addr: addr, Group: g, Name: nome, Links: links,
		Fallback: "hub", // para onde vão se este for desligado com o processo de pé
		Setup: func(s *server.Server) error {
			tablist.Attach(s, tablist.Options{})
			_, err := s.NewWorld(nome, world.NewFlat(16, 64))
			return err
		},
	})
}

func subirRede() (*guilan.Group, []*guilan.Host, error) {
	g := guilan.NewGroup()
	hub, err := servidor(g, "hub", "127.0.0.1:25565",
		guilan.Link{Command: "arena", Help: "Vai para a arena", To: "arena"})
	if err != nil {
		return nil, nil, err
	}
	arena, err := servidor(g, "arena", "127.0.0.1:25566",
		guilan.Link{Command: "hub", Help: "Volta ao hub", To: "hub", Notice: "Use /hub para voltar."})
	if err != nil {
		hub.Stop(protocol.T("Erro ao iniciar."), time.Second)
		return nil, nil, err
	}
	return g, []*guilan.Host{hub, arena}, nil
}

func desligarRede(g *guilan.Group, hosts []*guilan.Host) {
	g.Shutdown() // o processo vai sair: ninguém é remanejado
	for _, h := range hosts {
		h.Stop(protocol.T("Servidor desligado."), 5*time.Second)
	}
	g.Close(5 * time.Second)
}
```

- `Link.Allow` pode recusar a passagem (e deve explicar ao jogador por quê).
- No console, `/arena <comando>` roda o comando no outro servidor.
- Por código: `p.MoveTo(outroHost.Server)`, na goroutine do mundo do jogador. `p.Moved()` reconhece quem chegou assim.
- Nicks são exclusivos no grupo todo.
- `guilan.LinksTo(permite, "arena", "bedwars")` cria de uma vez um link para cada nome, com o comando de mesmo nome.
- `h.Evacuate(prazo)` fecha a porta e leva todos ao `Fallback` com o jogo ainda de pé; `h.Stop` já faz isso sozinho.
- O que um jogador carrega entre servidores não inclui inventário nem `Value`: persista o que importar.

## Servidor de login separado

`LoginServer` nomeia o membro do grupo onde se loga; `LoginHome`, no servidor de login, para onde mandar quem conectou direto nele.

## Atualizar sem derrubar

1. O processo antigo e o novo abrem a mesma porta com `ReusePort: true`.
2. O antigo chama `Drain`: para de aceitar e manda cada cliente reconectar.
3. Só então chama `Stop`.

```go
func drenar(h *guilan.Host, salvo func(*server.Player) bool) {
	sinal := make(chan os.Signal, 1)
	signal.Notify(sinal, syscall.SIGUSR1)
	<-sinal
	// salvo devolve true quando o progresso do jogador está gravado.
	h.Drain(context.Background(), salvo)
	h.Stop(protocol.T("Atualizado."), 5*time.Second)
}
```

Clientes anteriores à 1.20.5 não podem ser transferidos e seguem no processo antigo até saírem. `TransferAddr` diz para qual endereço mandá-los, se não for o mesmo.

Para transferir um jogador para outro endereço por conta própria: `p.Reconnect`, `p.Redirect(porta, aviso)` e `p.RedirectTo(host, porta, aviso)`, só em clientes com `p.CanTransfer()`.

## Chave dos itens disfarçados

Clientes antigos veem alguns itens sob outro nome. Chame `guilan.LoadItemKey("item.key")` antes do primeiro `Start`, para que esses itens continuem reconhecidos após reiniciar.
