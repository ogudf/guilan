# 4. Tab pronto

`guilan/tablist` mantém a lista de cada cliente, o cabeçalho, o rodapé e os anúncios de entrada e saída. Substitui o código manual do [guia Jogadores](1-jogadores.md). Use um dono só para `PlayerInfo`: não junte com aquele código nem com `guilan/rooms`.

```go
func tab(s *server.Server) *tablist.List {
	return tablist.Attach(s, tablist.Options{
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
	})
}
```

Todas as opções são opcionais. Sem `Visible`, cada um vê quem está no mesmo mundo. As funções rodam em goroutines de mundo ou no coordenador: use só métodos seguros para concorrência.

A lista se atualiza a cada segundo e na troca de mundo; `Refresh` força na hora.

## Juntando

```go
func setupTab(s *server.Server) error {
	_, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	lista := tab(s)
	s.Commands.Register(server.Command{Name: "atualizartab", Run: func(c *server.CommandContext) { lista.Refresh() }})
	return err
}
```
