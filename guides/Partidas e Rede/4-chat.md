# 4. Canais de chat e mensagem privada

`Hooks.Chat` entrega cada mensagem antes de ir ao ar. Cancele e distribua como quiser. Os hooks do motor (moderação, antibot) rodam antes: quem está mutado chega com `e.Cancelled` ligado.

## Local e global

Mensagem começando com `!` vai para todos; as outras, só a quem está perto. O hook roda no mundo do autor, então ler posições dos vizinhos é seguro.

```go
func canais(s *server.Server) {
	s.Hooks.Chat.Add(server.Pass(func(e *server.ChatEvent) {
		if e.Cancelled {
			return
		}
		e.Cancelled = true
		autor := e.Player
		if resto, global := strings.CutPrefix(e.Message, "!"); global {
			s.Broadcast(protocol.Join(protocol.C("gold", "[G] "), protocol.T(autor.Name()+": "+resto)))
			return
		}
		msg := protocol.Join(protocol.C("gray", "[L] "), protocol.T(autor.Name()+": "+e.Message))
		for _, p := range autor.World().Players() {
			if p.Location().Distance(autor.Location().Vec3) <= 40 {
				p.Message(msg)
			}
		}
	}))
}
```

## Privado, com resposta

`s.Player` e `Message` são seguros de qualquer goroutine.

```go
type chaveUltimo struct{}

func sussurrar(s *server.Server, de *server.Player, nick, texto string) {
	para := s.Player(nick)
	if para == nil {
		de.Message(protocol.C("red", "Jogador não encontrado."))
		return
	}
	para.SetValue(chaveUltimo{}, de.Name())
	para.Message(protocol.C("light_purple", "De "+de.Name()+": "+texto))
	de.Message(protocol.C("light_purple", "Para "+para.Name()+": "+texto))
}

func privado(s *server.Server) {
	s.Commands.Register(server.Command{Name: "msg", Help: "/msg <nick> <texto>", Run: func(c *server.CommandContext) {
		if c.Player != nil && len(c.Args) > 1 {
			sussurrar(c.Server, c.Player, c.Args[0], strings.Join(c.Args[1:], " "))
		}
	}})
	s.Commands.Register(server.Command{Name: "r", Help: "/r <texto>", Run: func(c *server.CommandContext) {
		if c.Player == nil || c.Line == "" {
			return
		}
		if nick, ok := c.Player.Value(chaveUltimo{}).(string); ok {
			sussurrar(c.Server, c.Player, nick, c.Line)
		}
	}})
}
```

Se o jogo tem mute ([Moderação](1-salas-times-moderacao.md)), confira `roles.Active` também em `/msg` e `/r`: o automático só cobre o chat.

## Juntando

```go
func setupChat(s *server.Server) error {
	_, err := s.NewWorld("spawn", world.NewFlat(64, 64))
	canais(s)
	privado(s)
	return err
}
```
