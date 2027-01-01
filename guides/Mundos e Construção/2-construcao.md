# 2. Construção (`/build`)

As ferramentas vêm ligadas em todo servidor (`guilan.Config.NoBuild` as deixa de fora). Um admin digita `/build on`, recebe a hotbar (varinha, blocos, operações, copiar, desfazer, esquemas, regras) e `/build off` devolve o inventário. Uso detalhado em [CONSTRUCAO.md](../CONSTRUCAO.md).

**Jogadores comuns não quebram nem colocam blocos em nenhum mundo editável, e por padrão todos são.** Portas e alçapões também só abrem com uma regra. Num jogo em que se constrói, use `Config.NoBuild: true` ou deixe os mundos de jogo fora de `Editable`.

## Ajustar

```go
func comConstrucao(addr string) (*guilan.Host, error) {
	return guilan.Start(guilan.Config{
		Addr: addr,
		Build: &edit.Options{
			Dir:     "dados", // onde ficam mundos/ e esquemas/
			IsAdmin: func(p *server.Player) bool { return strings.EqualFold(p.Name(), "dono") },
			// Só no spawn e nos mundos criados pelas ferramentas.
			Editable: func(w *server.World) bool { return w.Name() == "guilan:spawn" },
			Left: func(p *server.Player) {
				p.Inventory().Set(server.SlotHotbar+8, protocol.Stack(mcdata.ItemID(data.ItemCompass), 1))
			},
		},
		Setup: setupConstrucao,
	})
}
```

## Usar o spawn salvo

`LoadSpawn` devolve o mundo que os admins salvaram, ou o seu padrão se não houver.

```go
func setupConstrucao(s *server.Server) error {
	blocos := edit.LoadSpawn("dados", s.Log(), func() *world.World { return world.NewFlat(32, 64) })
	_, err := s.NewWorld("spawn", blocos)
	return err
}
```

`edit.LoadWorld(caminho)` carrega qualquer mundo salvo, e `edit.IsCustom(w)` reconhece os criados pelas ferramentas.

## Jogos que interceptam pacotes

Se o seu `Hooks.Packet` devolve `false`, deixe passar o que a construção precisa. O gerente chega em `OnBuild`.

```go
func interceptar(c *guilan.Config, bloquear func(protocol.Packet) bool) {
	var ferramentas *edit.Manager
	c.OnBuild = func(m *edit.Manager) { ferramentas = m }
	anterior := c.Setup
	c.Setup = func(s *server.Server) error {
		s.Hooks.Packet.Add(func(p *server.Player, pk protocol.Packet) bool {
			if ferramentas != nil && ferramentas.Passthrough(p, pk) {
				return true
			}
			return !bloquear(pk)
		})
		return anterior(s)
	}
}
```

`h.Build.Building(p)` diz se o jogador está construindo: útil para não aplicar regras de partida nele.
