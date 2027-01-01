---
name: guilan-vindo-do-spigot
description: Tabela de equivalências entre Spigot/Paper/Bukkit e o motor Guilan. Use quando o pedido vier em termos de Bukkit (plugin.yml, BukkitRunnable, PlayerJoinEvent, ItemMeta, WorldGuard, Vault), ao portar um plugin Java ou quando houver risco de inventar APIs do Bukkit em Go.
---

# Do Spigot para o Guilan

Não há compatibilidade binária: plugins `.jar`, `plugin.yml`, NMS, WorldEdit, Vault e datapacks não rodam. Porte a **ideia**, não o código linha a linha.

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
| WorldEdit | `/build` (`guilan-construcao`) |
| Citizens | `server.NewMannequin` e `OnInteract` |
| Vault | `c.Provide` e `plugin.Service` |
| LuckPerms | `Command.Allow` e `h.Roles` |
| AuthMe | `Config.Accounts` |
| BungeeCord, Velocity | `guilan.Group` |
| ViaVersion, ProtocolLib | embutido; `p.Send`, `Hooks.Packet` |
| `player.performCommand` | `s.Execute` roda como **console**; prefira chamar a função Go |

## Diferenças que pegam

- **Morte**: o motor não mostra "morreu" nem renasce sozinho. Sem o pacote `combat`, atacar nem causa dano.
- **Blocos** vêm travados até em Sobrevivência, por causa do `/build`: `Config.NoBuild: true` libera.
- **Lista do tab** não é automática: `tablist.Attach`.
- **Mobs** não têm IA vanilla nem busca de caminho, e não nascem sozinhos.
- **Geração de terreno** não existe: carregue um mapa ou gere no código.
- Altura fixa de y 0 a 255. Um mapa 1.18+ perde o que estiver fora disso.
- Conteúdo de baús, placas e entidades do mapa não é carregado.
- Gamerules e dificuldade: veja `World.Rules`, `Hunger` e `Starvation`.

## Exemplo portado

Java: dar 5 corações extras a quem entra no mundo "arena" e avisar depois de 3 s.

```go
func setup(s *server.Server) error {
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
