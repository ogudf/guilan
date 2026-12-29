# data

Constantes com todos os nomes do registro ([mcdata](../mcdata/)). Um nome digitado errado vira erro de compilação, em vez de pânico com o servidor rodando.

```go
stairs := mcdata.StateWith(data.BlockOakStairs, data.PropFacing, data.ValueEast)
apple := protocol.Stack(mcdata.ItemID(data.ItemApple), 3)
p.AddEffect(data.EffectSpeed, 1, 30*server.TickRate, true)
w.Sound(data.SoundBlockNoteBlockPling, at, 1, 1)
```

São strings sem tipo: servem em qualquer lugar que receba um nome.

| Prefixo | Conteúdo | Lista |
|---|---|---|
| `Block` | blocos | `Blocks` |
| `Item` | itens | `Items` |
| `Entity` | entidades | `Entities` |
| `Effect` | efeitos de poção | `Effects` |
| `Enchant` | encantamentos | `Enchants` |
| `Particle` | partículas | `Particles` |
| `Sound` | sons | `Sounds` |
| `Prop` | propriedades de estado de bloco | `Properties` |
| `Value` | valores dessas propriedades | `Values` |

O identificador é o prefixo mais o nome em CamelCase: `oak_stairs` vira `BlockOakStairs`, `entity.player.levelup` vira `SoundEntityPlayerLevelup`. As listas são ordenadas; não as altere.

Não há garantia de que um valor exista em toda propriedade: `With` devolve o estado sem mudança quando o bloco não aceita.

## Atualizar

Os arquivos são gerados a partir do `mcdata`. Depois de mudar o registro:

```sh
go generate ./data
```

O teste do pacote falha se isso for esquecido.
