---
name: guilan-comandos
description: Criar comandos com barra num servidor Guilan, com permissão, argumentos, sugestões no Tab e execução pelo console. Use ao adicionar ou corrigir um comando, restringir a admins ou VIPs, ou rodar comandos pelo código.
---

# Comandos

```go
type chaveVIP struct{}

func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	s.Commands.Register(server.Command{
		Name:    "dar",
		Aliases: []string{"give"},
		Help:    "/dar <nick> <item> [quantidade]",
		OpOnly:  true, // admins e console
		Run:     dar,
		Complete: func(c *server.CommandContext) []string { // candidatos ao último argumento
			switch len(c.Args) {
			case 1:
				var nicks []string
				for _, p := range c.Server.Players() {
					nicks = append(nicks, p.Name())
				}
				return nicks
			case 2:
				return data.Items
			}
			return nil
		},
	})
	s.Commands.Register(server.Command{
		Name:       "voar",
		Help:       "Liga o voo",
		PlayerOnly: true, // o console é recusado; c.Player nunca é nil
		// Quem não passa nem vê o comando.
		Allow: func(p *server.Player) bool { return p.Value(chaveVIP{}) == true },
		Run:   func(c *server.CommandContext) { c.Player.SetFlight(!c.Player.CanFly(), true) },
	})
	return nil
}

func dar(c *server.CommandContext) {
	if len(c.Args) < 2 {
		c.Reply(protocol.C("red", "Uso: /dar <nick> <item> [quantidade]"))
		return
	}
	alvo := c.Server.Player(c.Args[0])
	id, ok := mcdata.LookupItem(c.Args[1]) // ItemID entraria em pânico com nome errado
	if alvo == nil || !ok {
		c.Reply(protocol.C("red", "Jogador ou item desconhecido."))
		return
	}
	n := 1
	if len(c.Args) > 2 {
		v, err := strconv.Atoi(c.Args[2])
		if err != nil || v < 1 || v > 64 {
			c.Reply(protocol.C("red", "Quantidade de 1 a 64."))
			return
		}
		n = v
	}
	// O alvo pode estar em outro mundo: vá até a goroutine dele.
	alvo.Do(func() { alvo.Inventory().Add(protocol.Stack(id, n)) })
	c.Reply(protocol.C("green", "Entregue."))
}

func virarVIP(p *server.Player) {
	p.SetValue(chaveVIP{}, true)
	p.Server().Commands.Refresh(p) // reenvia a lista, agora com /voar
}
```

## Campos

| Campo | Efeito |
|---|---|
| `Name`, `Aliases` | sem a barra |
| `Help` | texto do `/ajuda` |
| `OpOnly` | admins e console |
| `PlayerOnly` | recusa o console |
| `Allow` | permissão própria; roda em qualquer goroutine, então só métodos seguros. O console sempre pode |
| `Secret` | os argumentos nunca vão ao log (senhas) |
| `Complete` | sugestões; não consulte banco aqui |

`c.Args` são as palavras, `c.Line` é tudo após o nome, `c.Reply` responde a quem chamou.

## Regras

- `Run` roda na goroutine do mundo de quem chamou, ou no coordenador quando vem do console. **Sem `PlayerOnly`, `c.Player` pode ser nil.**
- Para agir em outro jogador use `alvo.Do`.
- Banco dentro do comando: `c.Player.Async` (`guilan-concorrencia`).
- `Register` **substitui** um comando de mesmo nome, inclusive do motor. Dentro de um plugin use `c.Command`, que não toma o nome de ninguém.
- Permissão por cargo: `Allow: roles.IsStaff` ou `roles.IsAdmin` (`guilan-moderacao`).
- Do código: `s.Execute("dar ana stone 5", func(protocol.Text) {})` roda como console.
- Bloquear comandos em combate ou na partida: `Hooks.Command`, com `e.Name`.
