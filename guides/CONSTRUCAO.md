# Construção no servidor

Ferramentas para construir e configurar o comportamento de blocos direto no jogo, sem plugin no cliente. Fazem parte do **motor** (`guilan/edit`) e funcionam em qualquer servidor feito com ele. Por padrão, **só admins** usam; moderadores não têm acesso.

## Uso em outro servidor
`guilan.Start` liga as ferramentas em todo servidor (`Config.NoBuild` as deixa de fora); por padrão só os admins (`/setadmin`) constroem. Para mudar:
```go
guilan.Start(guilan.Config{
	// ...
	Build: &edit.Options{
		IsAdmin: func(p *server.Player) bool { return p.Name() == "dono" },
	},
})
```
Para experimentar: `go run github.com/ogudf/guilan/cmd/guilan@latest -admin SeuNick`. Opções, todas com padrão:

| Campo | Padrão | Para quê |
|---|---|---|
| `IsAdmin` | admins do motor | quem constrói |
| `Editable` | todo mundo que não é `Manual` | proibir mundos (partidas, ...) |
| `Left` | nada | redesenhar itens que o jogo põe na hotbar |
| `Dir` | diretório atual | onde ficam `mundos/` e `esquemas/` |
| `Log` | o do servidor | |

Se o jogo intercepta pacotes (`Hooks.Packet` devolvendo `false`), deve deixar passar aqueles em que `Passthrough(p, pk)` é verdadeiro (o gerenciador chega em `Config.OnBuild`). Para carregar o spawn salvo: `edit.LoadSpawn(dir, log, padrão)`.

## O único comando

| Comando | Efeito |
|---|---|
| `/build on` | guarda o inventário, o modo de jogo e o voo, liga o criativo (gamemode 1) e entrega a hotbar de construção |
| `/build off` | devolve o inventário, o modo de jogo e o voo de antes do `/build on` |

Todo o resto é feito com itens e menus. O inventário também é devolvido ao trocar de mundo (inclusive ao entrar numa partida), ao desconectar, ao morrer, no desligamento e quando o admin perde o cargo (em até 1 s).

## Onde se pode construir
- Nos **mundos de construção** criados por admins, sempre.
- Nos mundos do jogo que `Editable` aceitar. O padrão aceita **todos** os que não são `Manual`: se há partidas, exclua os mundos delas.

Nesses mundos valem as regras de bloco, e jogadores comuns não quebram, não colocam e não abrem portas sem uma regra. Um jogo em que se constrói precisa de `Config.NoBuild: true` ou de `Editable` devolvendo `false` nos mundos dele.

## Hotbar
| Slot | Item | Uso |
|---|---|---|
| 1 | Varinha (machado de madeira) | esquerdo num bloco: posição 1; direito: posição 2 |
| 2 | Blocos e máscara (pó de blaze) | direito: menu |
| 3 | Operações e formas (tijolo) | direito: menu |
| 4 | Copiar e colar (papel) | direito: menu; agachado num bloco: prévia da colagem ali |
| 5 | Confirmar (corante verde) | direito: aplica a prévia; agachado: cancela |
| 6 | Desfazer (relógio) | direito: desfaz; agachado: refaz |
| 7 | Esquemas e mundos (livro) | direito: menu |
| 8 | Regras de bloco (etiqueta) | direito num bloco: criar regras; no ar: listar |
| 9 | Mostrar/esconder (estrela do Nether) | direito: alterna; **nunca se esconde** |

As ferramentas não quebram blocos nem podem ser largadas ou substituídas pelo inventário criativo.

### Construir à mão
Aperte o slot 9: as ferramentas somem e os slots 1 a 8 passam a ser **a sua hotbar** (na primeira vez, só uma pedra), com blocos do inventário criativo, colocando e quebrando normalmente. Ao mostrar as ferramentas de novo, essa hotbar é guardada; ela volta ao esconder, mesmo depois de `/build off` e `/build on` (dura enquanto você estiver conectado). Com as ferramentas escondidas os blocos fantasmas também somem.

## Blocos fantasmas (prévia)
A prévia existe **só no seu cliente**; o mundo não muda até confirmar.
- Seleção: moldura de vidro branco, com vidro verde na posição 1 e azul na 2.
- Operações: os blocos como vão ficar; o que será apagado aparece em vidro vermelho.
- Acima de 6.000 blocos, só a moldura amarela da área afetada.
- **Confirmar** aplica exatamente o que foi mostrado (inclusive padrões aleatórios). **Cancelar** (corante verde agachado) descarta a prévia; sem prévia, interrompe a edição em andamento; sem edição, limpa a seleção.

## Menus
**Blocos e máscara**: clique esquerdo num bloco põe ou tira do padrão; direito, da máscara. Botões para digitar um padrão (`50%stone,50%cobblestone`, `oak_stairs[facing=east]`) ou uma máscara (`stone,dirt`, `!air`, `#existente`), limpar e inverter a máscara.

**Operações e formas**: preencher, substituir (os blocos da máscara; sem máscara, tudo que não é ar), paredes, contorno, esvaziar, contar, esfera, esfera oca, cilindro, cilindro oco. Raio e altura: esquerdo aumenta, direito diminui, shift de 5 em 5. Formas são centradas em você.

**Copiar e colar**: copiar, recortar, colar aqui (direito: sem o ar), girar 90°, espelhar, mover e empilhar a seleção (na direção para onde você olha), distância/vezes. A colagem usa a posição dos pés como referência, a mesma de quando você copiou.

**Esquemas e mundos**: salvar o copiado como esquema, carregar (abre a prévia) ou apagar (shift) um esquema, salvar este mundo, ir/carregar/descarregar (shift) mundos, criar mundo plano ou vazio, modo do mundo e ponto de nascimento.

**Texto livre** (nome de esquema ou mundo, mensagem, som, padrão): depois do clique o servidor pede no chat. Essa linha **não é publicada nem registrada**. `cancelar` desiste; o pedido vale 1 minuto.

## Operações grandes
- **Não há limite de blocos por operação** (nem de cópia, raio ou repetições, dentro das coordenadas do mundo).
- O cálculo usa todos os núcleos, fora do tick; o mundo só troca seções de 16x16x16 prontas, então o servidor continua respondendo. Uma edição por mundo de cada vez.
- Os outros jogadores veem as mudanças à medida que cada lote fica pronto. O envio é dosado para não derrubar clientes lentos (cerca de 24 seções visíveis por tick).
- O progresso aparece acima da hotbar; "cancelar" interrompe (o que já foi feito pode ser desfeito).
- O que limita é a memória: cópias que não cabem são recusadas, e a edição para, avisando, se restarem menos de 512 MB livres (só medido no Linux).
- Prévia de regiões acima de 200.000 blocos mostra só a moldura.
- **Desfazer** fica em arquivos (`mundos/.desfazer/`), sem limite de tamanho: 20 operações por admin (ao passar disso, você é avisado de que a mais antiga saiu). Se não der para gravar o desfazer, a operação para e o último lote é revertido. Vale só no mundo onde foi feito e não sobrevive à desconexão.
- Salvar mundo (`.mca`) tem os próprios limites (ver `MCA.md`); um mundo maior que isso não pode ser salvo.

## Mundo Próprio
No livro (Esquemas e mundos), a opção **Mundo Próprio**:
- **Ligar** leva você a uma cópia do mundo atual que só você vê (no mesmo lugar, ainda em modo construção).
- **Desligar** leva de volta ao mundo normal. **Nada é aplicado sozinho** e a cópia continua guardada para voltar depois.
- **Aplicar** grava no mundo normal apenas o que você mudou (dá para desfazer lá; o que outros fizeram nas demais posições é mantido).
- **Descartar** (shift + clique) apaga a cópia.
- `/build off`, morte, perda do cargo e troca de mundo também tiram você da cópia. A cópia fica na memória até descartar ou o servidor reiniciar; aplique e salve antes.
- Regras de bloco não são copiadas: são as do mundo normal, e mudá-las dentro da cópia vale para os dois.

## Arquivos
| Caminho | Conteúdo |
|---|---|
| `mundos/<nome>/` | mundo salvo (formato Anvil, ver `MCA.md`). Um `mundos/<nome>.mca` colocado à mão também é carregado |
| `mundos/spawn/` | o spawn salvo; só é usado ao ligar se o jogo chamar `edit.LoadSpawn`. Apague para voltar ao original |
| `mundos/regras.json` | regras de bloco e modo dos mundos (gravado a cada mudança) |
| `esquemas/<nome>.esq` | esquemas (JSON com gzip, blocos por nome) |

Nada disso fica no PostgreSQL. Alterações não salvas em um mundo se perdem ao reiniciar.

## Regras de bloco
Com a etiqueta, clique num bloco. No menu, escolha **onde vale** (este bloco, a seleção, todo bloco deste tipo, deste tipo em todos os mundos, todo bloco), **quando** (clicar, quebrar, colocar, pisar) e a ação:

| Ação | Efeito |
|---|---|
| Permitir / Negar | libera ou bloqueia o evento |
| Abrir e fechar / Abrir por 3 s | porta, alçapão ou porteira |
| Abrir outro bloco | depois clique na porta: botão ou placa que abre à distância |
| Teleportar | vá ao destino e clique no chão com a etiqueta (em outro mundo, ligue o `/build` de novo) |
| Mensagem / Som | texto ou nome do som pedidos no chat |
| Trocar um bloco | o bloco clicado depois vira o primeiro bloco do padrão |
| Lançar | para cima ou para onde você olha |

Para remover: "Remover as regras deste bloco" ou "Listar regras" (clique remove).

- Entre permissões vale a mais específica (bloco, região, tipo, todo bloco) e, empatando, a mais nova. Todas as ações do nível mais específico rodam. "Negar" também impede "abrir"; mensagem e teleporte ainda rodam.
- Jogadores comuns **não quebram nem colocam** nada sem uma regra "permitir". Para isso o mundo precisa estar em modo **sobrevivência** (em aventura o servidor e o cliente impedem).
- Quem está em `/build on` ignora "negar".
- Portas e alçapões só abrem com uma regra. Com item na mão, agachar coloca o bloco em vez de acionar.

## Limitações
- `/build off` volta ao modo de jogo de antes; num mundo criado pelo menu, quem estava em sobrevivência ou aventura fica no "Modo do mundo". No spawn continua sem quebrar nem colocar.
- O que estiver no inventário criativo fora da hotbar se perde ao desligar (são blocos do criativo).
- Não há comando para voltar ao spawn: para jogadores comuns num mundo de construção, crie uma regra de teleporte para o spawn.
- Entidades, baús e placas não são copiados.
