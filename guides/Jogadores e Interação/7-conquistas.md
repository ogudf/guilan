# 7. Conquistas

As conquistas do próprio Minecraft, com a tela e o anúncio no chat. Vêm desligadas e só clientes 1.12 ou mais novos as têm. Ligue em tudo com `server.Options{Advancements: true}` ou num mundo:

```go
func setupConquistas(s *server.Server) error {
	w, err := s.NewWorld("sobrevivencia", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	w.Advancements = true
	// Roda quando alguém completa uma.
	s.Hooks.Advancement.Add(server.Pass2(func(p *server.Player, id string) { // "minecraft:story/root"
		p.Inventory().Add(protocol.Stack(mcdata.ItemID(data.ItemEmerald), 3))
	}))
	s.Commands.Register(server.Command{Name: "raiz", PlayerOnly: true, Run: func(c *server.CommandContext) {
		c.Player.GrantAdvancement("minecraft:story/root") // todos os critérios de uma vez
		c.Reply(protocol.T(strconv.FormatBool(c.Player.HasAdvancement("minecraft:story/root"))))
	}})
	return nil
}
```

## O que o servidor vê sozinho

Itens no inventário, blocos colocados, mortes e, com a fome ligada, comida. O resto (biomas, dimensões, fabricar) só sai com `p.Grant(conquista, critério)` ou `p.GrantAdvancement(id)`. Se o seu jogo termina uma refeição por conta própria, avise com `p.Consumed(item)`.

## Salvar

O progresso vive em memória. `server.AdvancementProgress` tem uma linha por critério e serve de modelo do GORM:

```go
func salvarConquistas(s *server.Server, db *gorm.DB) error {
	if err := db.AutoMigrate(&server.AdvancementProgress{}); err != nil {
		return err
	}
	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		id := p.ID().String()
		p.Async(func(ctx context.Context) func() { // não segura a entrada dos outros
			var linhas []server.AdvancementProgress
			if err := db.WithContext(ctx).Where("player = ?", id).Find(&linhas).Error; err != nil {
				s.Log().Error("conquistas", "err", err)
				return nil
			}
			return func() { p.LoadAdvancements(linhas) }
		})
	}))
	s.Hooks.Criterion.Add(server.Pass2(func(p *server.Player, l server.AdvancementProgress) {
		p.Async(func(ctx context.Context) func() {
			if err := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&l).Error; err != nil {
				s.Log().Error("conquistas", "err", err)
			}
			return nil
		})
	}))
	return nil
}
```

O `db` é o de `h.DB()` ou de `guilan.OpenDatabase` ([Salvando dados](../Contas%20e%20Seguran%C3%A7a/2-salvando-dados.md)). Algo ganho antes de a carga terminar pode ser anunciado de novo.

## Conquistas do seu jogo

O motor só conhece as do Minecraft. Para próprias, guarde um conjunto no registro do jogador e anuncie por título e som:

```go
func conquistar(p *server.Player, feitas map[string]bool, id, nome string) {
	if feitas[id] {
		return
	}
	feitas[id] = true
	p.Title(protocol.C("gold", "Conquista!"), protocol.T(nome), 10, 60, 20)
	p.PlaySound(data.SoundUiToastChallengeComplete, p.Location().Vec3, 1, 1)
}
```
