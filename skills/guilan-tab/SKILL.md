---
name: guilan-tab
description: Lista de jogadores (tab) num servidor Guilan com o pacote tablist, incluindo cabeçalho, rodapé, prefixos e mensagens de entrada e saída. Use ao personalizar o tab ou quando os jogadores não enxergam uns aos outros.
---

# Tab

O motor **não envia a lista sozinho**, e um jogador fora da lista **não é desenhado** no mundo. Todo servidor precisa de um dono para ela: `tablist`, ou `rooms`, nunca os dois.

```go
func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	lista := tablist.Attach(s, tablist.Options{
		// Como "quem" vê "p".
		Name: func(quem, p *server.Player) protocol.Text {
			if p.Op() {
				return protocol.Join(protocol.C("red", "[ADMIN] "), protocol.T(p.Name()))
			}
			return protocol.C("gray", p.Name())
		},
		Header: func(p *server.Player) (protocol.Text, protocol.Text) {
			return protocol.C("gold", "Meu Servidor"),
				protocol.T(fmt.Sprintf("Online: %d  Ping: %d ms", len(s.Players()), p.Ping()))
		},
		Joined: func(p *server.Player) protocol.Text { return protocol.C("yellow", p.Name()+" entrou.") },
		Left:   func(p *server.Player) protocol.Text { return protocol.C("yellow", p.Name()+" saiu.") },
		// Visible: nil lista quem está no mesmo mundo.
	})
	s.Commands.Register(server.Command{Name: "atualizartab", OpOnly: true,
		Run: func(*server.CommandContext) { lista.Refresh() }})
	return nil
}
```

Atualiza a cada segundo e na hora quando alguém troca de mundo. `Refresh` força, de qualquer goroutine.

## Listar o servidor inteiro

```go
func todos(viewer, p *server.Player) bool { return true }
```

Passe em `Options.Visible`. Listar não faz o jogador aparecer em outro mundo.

## Regras

- As funções rodam em qualquer goroutine: só métodos seguros (`Name`, `Ping`, `Op`, `GameMode`, `World`, `Value`). **Não** use `Health` nem `Location`.
- Se `Visible` negar alguém do mesmo mundo, o cliente não o desenha. Para esconder alguém de propósito, use `Hooks.CanSee` ou `p.Hide(outro)`.
- Com `rooms` o tab já é cuidado: não anexe `tablist` nem envie `PlayerInfo`.
- Cor do nome sobre a cabeça é dos times (`guilan-times`), não do tab.
- Cabeças não aparecem para contas não verificadas sem `mcnet.Options.TabAvatars` (1.20.5+).
- Na 1.7 não há cabeçalho nem rodapé.
