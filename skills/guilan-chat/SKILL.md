---
name: guilan-chat
description: Chat personalizado num servidor Guilan, com formato, canais local e global, mensagem privada, filtro e mute. Use ao mudar o formato do chat, separar o chat por mundo ou time, criar /msg e /r, ou bloquear mensagens.
---

# Chat

`Hooks.Chat` recebe cada mensagem antes de ir ao ar, na goroutine do mundo do autor. Cancele e distribua você mesmo.

```go
type chaveUltimo struct{}

func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(64, 64)); err != nil {
		return err
	}
	s.Hooks.Chat.Add(server.Pass(canais))
	s.Commands.Register(server.Command{Name: "msg", Help: "/msg <nick> <texto>", PlayerOnly: true, Run: func(c *server.CommandContext) {
		if len(c.Args) > 1 {
			sussurrar(c.Player, c.Args[0], strings.Join(c.Args[1:], " "))
		}
	}})
	s.Commands.Register(server.Command{Name: "r", Help: "/r <texto>", PlayerOnly: true, Run: func(c *server.CommandContext) {
		if nick, ok := c.Player.Value(chaveUltimo{}).(string); ok && c.Line != "" {
			sussurrar(c.Player, nick, c.Line)
		}
	}})
	return nil
}

func canais(e *server.ChatEvent) {
	if e.Cancelled { // mutado, spam, ou outro hook recusou
		return
	}
	e.Cancelled = true // daqui em diante a entrega é minha
	autor := e.Player
	if resto, global := strings.CutPrefix(e.Message, "!"); global {
		autor.Server().Broadcast(linha("gold", "[G] ", autor, resto))
		return
	}
	for _, p := range autor.World().Players() {
		if p.Location().Distance(autor.Location().Vec3) <= 40 {
			p.Message(linha("gray", "[L] ", autor, e.Message))
		}
	}
}

func linha(cor, canal string, autor *server.Player, msg string) protocol.Text {
	nome := protocol.C("green", autor.Name()).
		WithClick("suggest_command", "/msg "+autor.Name()+" ").
		WithHover(protocol.T("Enviar mensagem privada"))
	return protocol.Join(protocol.C(cor, canal), nome, protocol.T(": "+msg))
}

func sussurrar(de *server.Player, nick, texto string) {
	para := de.Server().Player(nick)
	if para == nil {
		de.Message(protocol.C("red", "Jogador não encontrado."))
		return
	}
	para.SetValue(chaveUltimo{}, de.Name())
	para.Message(protocol.C("light_purple", "De "+de.Name()+": "+texto))
	de.Message(protocol.C("light_purple", "Para "+para.Name()+": "+texto))
}
```

## Regras

- Texto do jogador vai por `protocol.T`, que não interpreta nada. **Nunca** passe por `ParseMarkup`: ele poderia escrever com cores do servidor. Um `Text` vindo de fora passa por `.Inert()`, que tira cliques.
- `protocol.Linkify(texto)` torna URLs clicáveis.
- Mute: sem `moderation.Config.Mute`, o motor já descarta o chat de quem está mutado. Comandos próprios como `/msg` **não** passam por `Hooks.Chat`: confira com `roles.Active(moderation.KindMute, nick)` neles (`guilan-moderacao`).
- Com `rooms`, o chat de cada sala já é separado. Ainda dá para formatar: cancele e entregue você.
- Chat de time: guarde o canal em `p.Value` e filtre com `teams` (`guilan-times`).
- Para enviar ao Discord ou gravar, use `s.Subscribe`, que não trava o jogo. Mensagem cancelada no hook **não** sai ali: quem entrega por conta própria, como acima, publica com `s.Publish(server.Event{...})`.
