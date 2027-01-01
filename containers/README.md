# containers

Faz os blocos com inventário funcionarem: baú (simples, duplo e armadilha), barril, ejetor, liberador, fornalha, alto-forno, defumador, funil e shulker. Também a criação na bancada e no inventário, e as mesas de ferraria, rebolo, cortador de pedra, tear e cartografia (abertas como janela de baú).

Shulker quebrada vira item e guarda o que tinha dentro.

O conteúdo fica **só em memória**: some ao reiniciar.

Liga-se com `Config.Containers`, ou `containers.Attach(srv)` antes de o servidor iniciar. Jogos que cuidam do próprio inventário podem usar só `ClickOwn`.

## Exemplo

```go
import (
	"github.com/ogudf/guilan/containers"
	"github.com/ogudf/guilan/drops"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func setup(s *server.Server) *containers.Manager {
	chests := containers.Attach(s)
	ground := drops.Attach(s)
	ground.Skip = containers.DropsItself
	chests.Drop = ground.Drop
	return chests
}

// na goroutine do mundo
func encher(chests *containers.Manager, w *server.World, pos protocol.BlockPos) {
	if slots := chests.Slots(w, pos); slots != nil {
		slots[0] = protocol.ItemStack{}
	}
}
```

## Troca com villagers

`server.Merchant` é o inventário de uma loja: a lista de ofertas, o nível e a experiência dela. Não é só para villagers: `BindMerchant` aceita qualquer entidade que não seja um player, como o vendedor ambulante (`wandering_trader`), um zumbi ou um armor stand. Cada `server.Trade` tem `Buy`, `Buy2` (opcional), `Sell`, `MaxUses` (0 é sem limite), `XP` para o villager e `Reward` para o jogador.

Um custo que é só item e quantidade aceita qualquer pilha daquele item sem `ItemStack.Tag`; um com nome, encantamento ou outro dado só aceita pilhas iguais.

```go
import (
	"github.com/ogudf/guilan/containers"
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// na goroutine do mundo
func padeiro(m *containers.Manager, w *server.World, at protocol.Location) error {
	item := func(nome string, n int) protocol.ItemStack { return protocol.Stack(mcdata.ItemID(nome), n) }
	loja := server.NewMerchant(protocol.T("Padeiro"),
		server.Trade{Buy: item("emerald", 1), Sell: item("bread", 6), MaxUses: 12, XP: 2})
	loja.ShowProgress = true

	villager, err := w.SpawnType("villager", at)
	if err != nil {
		return err
	}
	m.BindMerchant(villager, loja) // clique direito abre a loja

	loja.Add(server.Trade{Buy: item("emerald", 3), Sell: item("cake", 1)})
	loja.Restock() // zera os usos
	return nil
}
```

- Para um vendedor ambulante, troque o tipo e deixe `ShowProgress` desligado, como no jogo (sem barra de nível): `w.SpawnType("wandering_trader", at)`. Em clientes anteriores à 1.14 ele aparece como villager.
- `OpenMerchant(p, loja, nil)` abre sem villager, por um comando ou menu.
- Depois de mudar os campos na mão, chame `loja.Changed()` para as janelas abertas acompanharem.
- O `Merchant` pertence a um mundo: não compartilhe o mesmo entre mundos.
- Nada é salvo sozinho: grave os campos em `Hooks.Traded` e recarregue ao iniciar.
- `Hooks.Trade` roda em cada troca bem-sucedida e pode cancelar ou mudar `Paid`, `Result`, `XP` e `Reward`. Há também `MerchantOpen` (cancelável), `MerchantClose` e `TradeSelect`.
- A própria loja tem `OnOpen`, `OnClose` e `OnTrade`, que rodam depois dos de `Hooks`. Devolver `false` recusa:

```go
import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

func eventos(loja *server.Merchant) {
	loja.OnOpen.Add(func(e *server.MerchantEvent) bool {
		e.Merchant = e.Merchant.Clone() // ofertas só deste jogador
		e.Merchant.Trades = append(e.Merchant.Trades, server.Trade{
			Buy: protocol.Stack(mcdata.ItemID("emerald"), 1), Sell: protocol.Stack(mcdata.ItemID("apple"), 1)})
		return true
	})
	loja.OnTrade.Add(func(e *server.TradeEvent) bool {
		e.Reward += 5 // e.Paid são os itens pagos e e.Result o que sai
		return true
	})
	loja.OnClose.Add(func(p *server.Player, m *server.Merchant) bool {
		p.Message(protocol.T("Volte sempre"))
		return true
	})
}
```

Com `Clone`, os usos e a experiência ficam na cópia, que vale só até a janela fechar.
- Como no jogo, escolher uma oferta na lista leva o pagamento para a janela nos clientes 1.14 ou mais novos.

## Redstone

Com o [redstone](../server/README.md#redstone) ligado, um comparador lê o quanto cada recipiente está cheio, como no jogo. A resposta vem de `Hooks.ComparatorSignal`; um ouvinte seu que ponha `Found` tem prioridade.

## API

Assinaturas geradas a partir do código; tudo o que o pacote exporta está aqui.

### Tipos

#### Drag

```go
type Drag struct {
}
```

Estado guardado entre os pacotes de um mesmo arrasto de itens.

#### Manager

```go
type Manager struct {
	Drop func(w *server.World, at protocol.Vec3, it protocol.ItemStack)
}
```

Cuida dos recipientes de um servidor. `Drop`, se definido, solta a pilha no mundo (veja o pacote [drops](../drops/)): o conteúdo de recipientes quebrados e o que não couber no jogador.

- `func Attach(srv *server.Server) *Manager`  
  Adiciona os recipientes a `srv`. Chame antes de o servidor iniciar.
- `func (m *Manager) OpenMerchant(p *server.Player, mc *server.Merchant, entity *server.Entity) bool`  
  Abre a janela de troca; `entity`, se houver, é a entidade com que ela se fecha. Goroutine do mundo.
- `func (m *Manager) BindMerchant(e *server.Entity, mc *server.Merchant)`  
  Faz o clique direito em `e`, de qualquer tipo, abrir `mc`. Substitui `e.OnInteract`.
- `func (m *Manager) CloseMerchant(p *server.Player)`  
  Fecha a janela de troca de `p`, se houver.
- `func (m *Manager) Slots(w *server.World, pos protocol.BlockPos) []protocol.ItemStack`  
  Conteúdo do recipiente em `pos`, para o jogo ler ou preencher; nil se não houver. Goroutine do mundo.

### Funções

- `func ClickOwn(inv []protocol.ItemStack, cursor *protocol.ItemStack, d *Drag, c *protocol.ClickWindow)`  
  Aplica um clique da janela de inventário do próprio jogador sobre `inv` (índice = slot da janela), para jogos que guardam o inventário por conta própria. A armadura não sai do lugar e nada é jogado fora.
- `func DropsItself(state uint16) bool`  
  Informa se o item desse bloco é solto por este pacote ao quebrar, para o [drops](../drops/) não soltar de novo.
- `func ReturnCursor(inv []protocol.ItemStack, cursor *protocol.ItemStack)`  
  Devolve a pilha do cursor ao inventário ou à hotbar.
