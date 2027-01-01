# 6. Vindo do Spigot

Plugins `.jar`, `plugin.yml`, NMS, WorldEdit, Vault e datapacks não rodam aqui. Porte a **ideia**, não o código linha a linha.

## Equivalências

| Spigot | Guilan |
|---|---|
| `JavaPlugin`, `onEnable` | `Config.Setup`, ou `plugin.Api{OnEnable}` |
| `plugin.yml` | não existe; campos de `plugin.Api` e `server.Command` |
| `config.yml` | `envfile`, ou `c.Config(&cfg)` em JSON |
| `@EventHandler` | `s.Hooks.X.Add(...)` |
| `event.setCancelled(true)` | `e.Cancelled = true`, ou devolver `false` |
| `EventPriority.LOWEST` roda primeiro | **ao contrário**: `server.Max` roda primeiro, `Lowest` por último |
| `EventPriority.MONITOR` | não existe; para observar, `s.Subscribe` |
| `runTaskLater`, `runTaskTimer` | `w.After`, `w.Every` |
| `runTaskAsynchronously` e voltar ao principal | `p.Async(func(ctx) func())` |
| thread principal única | uma goroutine **por mundo**, sem thread principal |
| `Bukkit.getPlayer(nick)` | `s.Player(nick)`, nil se offline |
| `Bukkit.broadcastMessage` | `s.Broadcast(protocol.T(...))` |
| `ChatColor.RED + "x"` | `protocol.C("red", "x")` |
| `player.sendTitle` | `p.Title(titulo, sub, 10, 60, 20)` |
| `Material.STONE` (bloco) | `mcdata.State(data.BlockStone)` |
| `new ItemStack(Material.X, n)` | `protocol.Stack(mcdata.ItemID(data.ItemX), n)` |
| `ItemMeta`, `setLore` | campos de `protocol.ItemStack`, ou `items.New(...)` |
| `PersistentDataContainer` em item | `ItemStack.Tag` |
| metadata de jogador | `p.SetValue(chave{}, v)` |
| `InventoryHolder`, GUI de baú | `menu.Attach` e `menu.Menu` |
| `Scoreboard` lateral | `sidebar.Show` |
| `Team` | `teams.Attach` |
| `PlayerDeathEvent` | `combat.Options.Died` |
| `EntityDamageEvent` de jogador | `p.OnDamage`, ou opções do `combat` |
| `PlayerMoveEvent` para áreas | `regions.Attach` |
| WorldGuard | `regions` e `w.Rules.Protected` |
| WorldEdit | `/build` ([Construção](../Mundos%20e%20Constru%C3%A7%C3%A3o/2-construcao.md)) |
| Citizens | `server.NewMannequin` e `OnInteract` |
| Vault | `c.Provide` e `plugin.Service` |
| LuckPerms | `Command.Allow` e `h.Roles` |
| AuthMe | `Config.Accounts` |
| BungeeCord, Velocity | `guilan.Group` |
| ViaVersion, ProtocolLib | embutido; `p.Send`, `Hooks.Packet` |
| `player.performCommand` | `s.Execute` roda como **console**; prefira chamar a função Go |

## O que é diferente

- **Morte**: o motor não mostra "morreu" nem renasce ninguém. Sem `combat`, atacar nem causa dano ([Combate pronto](../Gameplay/4-combate-pronto.md)).
- **Blocos** vêm travados até em sobrevivência, por causa do `/build`: `Config.NoBuild: true` libera.
- **Lista do tab** não é automática: chame `tablist.Attach`.
- **Mobs** não nascem sozinhos, não têm a IA do jogo nem busca de caminho.
- **Terreno** não é gerado: carregue um mapa ou [monte no código](../Mundos%20e%20Constru%C3%A7%C3%A3o/4-mapas-por-codigo.md). A altura vai de y 0 a 255.
- Baús, placas e entidades de um mapa `.mca` não são carregados ([MCA](../MCA.md)).
- Gamerules e dificuldade: veja [Ambiente](../Mundos%20e%20Constru%C3%A7%C3%A3o/5-ambiente.md) e [Efeitos e fome](../Gameplay/7-efeitos-e-fome.md).

## Um exemplo portado

Dar absorção a quem entra no mundo "arena" e avisar depois de 3 segundos:

```go
func setupPortado(s *server.Server) error {
	arena, err := s.NewWorld("arena", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, w *server.World) {
		if w != arena {
			return
		}
		p.AddEffect(data.EffectAbsorption, 1, 60*server.TickRate, true) // nível II
		p.After(3*server.TickRate, func() { p.Message(protocol.C("gold", "Prepare-se!")) })
	}))
	return nil
}
```
