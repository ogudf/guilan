---
name: guilan-hooks
description: Eventos do motor Guilan (server.Hooks), como registrar e cancelar, prioridades e a lista de ganchos disponíveis. Use ao reagir a algo no jogo (entrar, andar, clicar, quebrar, atacar, conversar), impedir uma ação ou quando um evento não dispara ou roda na ordem errada.
---

# Hooks (eventos)

Cada campo de `s.Hooks` é uma fila. A função devolve `true` para seguir ou `false` para **parar a fila e recusar** o evento. `server.Pass` (e `Pass2`, `Pass3`, conforme o número de argumentos) adapta funções sem retorno.

```go
func proteger(s *server.Server, spawn *server.World) {
	// Forma direta: false recusa.
	s.Hooks.Dig.Add(func(e *server.DigEvent) bool {
		return e.Player.World() != spawn || e.Player.Op()
	})
	// Com Pass: recuse por e.Cancelled e a fila continua.
	s.Hooks.Place.Add(server.Pass(func(e *server.PlaceEvent) {
		if e.Player.World() == spawn && !e.Player.Op() {
			e.Cancelled = true
		}
	}), server.High)
}

func setup(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	proteger(s, w)
	return nil
}
```

Este exemplo só faz sentido com `Config.NoBuild: true` ou com `Editable` liberando o mundo; no padrão, o `/build` já recusa tudo. Para proteger um mundo inteiro basta `w.Rules.Protected = true`.

## Ordem

1. `Always`: anticheat, login, moderação, tab, regiões, menus, gravação. O jogo não pula.
2. `Add`: seus hooks e os dos plugins, de `server.Max` a `server.Lowest` (o **padrão**). No mesmo nível, **o último registrado roda primeiro**.
3. `Default`: o comportamento do motor (dano do `combat`, baús, drops, `/build`).

Consequências:

- Se a ordem entre dois hooks seus importa, dê prioridades explícitas. Não conte com a ordem das linhas.
- Com `Pass`, os hooks seguintes ainda rodam depois de um cancelamento. Comece com `if e.Cancelled { return }`.
- `Add` devolve a função que remove o hook e pode ser chamado com o servidor no ar.

## Lista

| Hook | Argumento | Quando |
|---|---|---|
| `PreJoin` | `*JoinEvent` | escolher mundo, posição e modo de entrada (coordenador) |
| `Join`, `Quit` | `*Player` | entrou, saiu (coordenador) |
| `EnterWorld`, `LeaveWorld` | `*Player, *World` | troca de mundo, inclusive a primeira |
| `WorldRemoved` | `*World` | limpe o que guardou sobre ele |
| `Tick` | `*World` | 20 vezes por segundo: mantenha leve |
| `Move` | `*MoveEvent` | cancelar puxa de volta |
| `Teleport`, `Velocity` | `*Player, ...` | movimento imposto pelo servidor |
| `Dig` | `*DigEvent` | início e fim de escavação (`Status`) |
| `Broken` | `*Player, pos, estado` | o bloco já quebrou |
| `Place` | `*PlaceEvent` | `State` pode ser trocado |
| `Use` | `*UseEvent` | botão direito; `Block` nil = no ar |
| `ReleaseUse` | `*Player` | soltou o arco |
| `Item` | `*ItemEvent` | largar (Q) ou trocar de mão |
| `HeldSlot` | `*Player, int` | mudou o slot da hotbar |
| `Action` | `*Player, ActionKind` | agachar, correr, planar |
| `Attack`, `Interact` | `*InteractEvent` | botão esquerdo e direito em entidade |
| `Swing`, `Stab` | `*Player, ...` | balançou o braço, estocada |
| `Chat` | `*ChatEvent` | mensagem |
| `Command` | `*CommandEvent` | comando prestes a rodar |
| `Click`, `Closed` | `*Player, ...` | janelas; `false` em `Click` = já tratado |
| `ClientCommand` | `*Player, int32` | ação 0 = botão de renascer |
| `Effect`, `EffectAction` | `*EffectEvent`, `*EffectActionEvent` | `guilan-efeitos` |
| `Eat`, `FoodChange`, `Exhaust`, `Regen`, `Starve` | eventos da fome | `guilan-fome` |
| `BlockContact` | `*BlockContactEvent` | `guilan-combate` |
| `Redstone`, `Piston`, `Dispense`, `TNT`... | eventos de redstone | `guilan-redstone` |
| `MerchantOpen`, `Trade`, `Traded`... | lojas | `guilan-villagers` |
| `Criterion`, `Advancement` | conquistas | `guilan-conquistas` |
| `CanSee` | `observador, *Entity` | `false` esconde a entidade |
| `Listed` | `observador, outro` | `false` esconde das sugestões de comando |
| `SkinChanged` | `*Player` | skin trocada |
| `Packet` | `*Player, Packet` | pacote recebido; `false` descarta |
| `Inbound` | `*Player, Packet` | na thread de rede: só métodos seguros |
| `WorldPanic` | `*World, any` | panic recuperado num tick |
| `Activity` | `*Player` | o jogador fez algo |

Assinatura exata: `go doc github.com/ogudf/guilan/server Hooks`.

## Casos que enganam

- **Largar item (Q) já chega cancelado.** Para permitir, `e.Cancelled = false` em `Hooks.Item`.
- **Aventura** impede cavar e colocar antes de qualquer hook.
- Seu hook devolveu `true` e mesmo assim o bloco volta? O `/build` recusa depois, na etapa `Default`, em todo mundo editável (o padrão). Use `Config.NoBuild: true` ou `edit.Options.Editable` (`guilan-construcao`).
- `Interact` e `OnInteract` podem disparar uma vez **por mão**: confira `e.Hand == protocol.MainHand`.
- `Use` no ar pode repetir após um clique em bloco sem efeito (`e.Repeat`).
- Hooks do jogo também rodam nas salas de login e de verificação do antibot: ignore com `guilan.InLogin(w)` e `guilan.InVerify(w)`.
- `Hooks.Move` roda muito. Para áreas, use `guilan-regioes`.

## Só observar

`s.Subscribe(256)` entrega chat, entradas e saídas num canal, para log ou ponte com o Discord. Nunca trava o jogo: com o buffer cheio, eventos são descartados.
