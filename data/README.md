# data

Constantes com todos os nomes do registro ([mcdata](../mcdata/)) e a tabela de versões da Java Edition. Com as constantes, um nome digitado errado vira erro de compilação, em vez de pânico com o servidor rodando.

```go
import "github.com/ogudf/guilan/data"
```

## Nomes do registro

```go
stairs := mcdata.StateWith(data.BlockOakStairs, data.PropFacing, data.ValueEast)
apple := protocol.Stack(mcdata.ItemID(data.ItemApple), 3)
p.AddEffect(data.EffectSpeed, 1, 30*server.TickRate, true)
w.Sound(data.SoundBlockNoteBlockPling, at, 1, 1)
```

As constantes são strings sem tipo: servem em qualquer lugar que receba um nome.

O identificador é o prefixo do grupo mais o nome em CamelCase:

| Nome no jogo | Constante |
|---|---|
| `oak_stairs` (bloco) | `BlockOakStairs` |
| `entity.player.levelup` (som) | `SoundEntityPlayerLevelup` |

Cada grupo tem também uma lista ordenada com todos os seus nomes, útil para validar entrada de jogador ou completar comandos. Não altere as listas.

| Prefixo | Conteúdo | Lista | Código |
|---|---|---|---|
| `Block` | blocos | `Blocks` | [blocks.go](blocks.go) |
| `Item` | itens | `Items` | [items.go](items.go) |
| `Entity` | tipos de entidade | `Entities` | [entities.go](entities.go) |
| `Effect` | efeitos de poção | `Effects` | [effects.go](effects.go) |
| `Enchant` | encantamentos | `Enchants` | [enchants.go](enchants.go) |
| `Particle` | partículas | `Particles` | [particles.go](particles.go) |
| `Sound` | sons | `Sounds` | [sounds.go](sounds.go) |
| `Prop` | propriedades de estado de bloco | `Properties` | [properties.go](properties.go) |
| `Value` | valores dessas propriedades | `Values` | [values.go](values.go) |

```go
if !slices.Contains(data.Items, name) {
	// item desconhecido: avise o jogador em vez de chamar mcdata.ItemID
}
```

`Prop` e `Value` não são ligados a um bloco: o compilador aceita qualquer combinação. Se o bloco não tem a propriedade ou o valor, `mcdata.With` e `mcdata.StateWith` devolvem o estado sem mudança, sem erro.

## Versões

```go
p, ok := data.Protocol("1.20.5") // 766, true
names := data.Versions[766]      // ["1.20.5" "1.20.6"]
all := data.Releases()           // de "1.7.2" em diante
```

| Símbolo | O que é |
|---|---|
| `func Protocol(version string) (int32, bool)` | número de protocolo de uma versão; `false` se ela não existe |
| `func Releases() []string` | todas as versões desde a 1.7.2, da mais antiga |
| `var Versions map[int32][]string` | versões de cada número de protocolo, desde a 1.7.2 |
| `var PreNetty map[string]int32` | versões anteriores à 1.7.2 e seus protocolos |

- A tabela lista versões existentes, **não** as suportadas pelo motor; para essas, use `protocol.Versions()`.
- Snapshots não entram, nem os de 1º de abril que o motor aceita (`protocol.Snapshots()`).
- `PreNetty` é separada porque a numeração recomeçou na 1.7.2 (47 é tanto a 1.4.2 quanto a 1.8). `Protocol` também reconhece essas versões, mas nenhum cliente delas consegue entrar.
- Não modifique os mapas nem as listas.

## Atualizar

As constantes e listas de nomes são geradas a partir do `mcdata`. Depois de mudar o registro:

```sh
go generate ./data
```

O teste do pacote falha se isso for esquecido. A tabela de versões, em [versions.go](versions.go), é mantida à mão.
