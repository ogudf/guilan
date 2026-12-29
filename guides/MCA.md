# Mundos em Anvil (`.mca`)

O motor carrega e salva mundos no formato do Minecraft vanilla: arquivos de região `r.X.Z.mca` (32x32 chunks, 512x512 blocos), com NBT e paletas de block states por **nome e propriedades**.

## API
```go
// Servidor (no Setup, ou fora das goroutines de mundo).
w, err := srv.LoadWorld("arena", "mapas/arena")

// Mundo em uso: copia na goroutine do mundo, grava em outra.
w.SaveMCA("mapas/arena", func(err error) { /* ... */ })

// Sem servidor (guilan/world).
blocos, perdas, err := world.LoadMCA("mapas/arena")
err = blocos.SaveMCA("mapas/copia")
```
`LoadWorld` registra um aviso no log quando há perdas. Sem servidor, elas vêm em `LoadInfo`: blocos desconhecidos (quantos e quais nomes), blocos fora da altura e chunks inacabados.

## Caminhos
| Caminho | Significado |
|---|---|
| termina em `.mca` | Um único arquivo de região. |
| qualquer outro | Pasta de mundo: `region/` e `level.dat`. |

Na carga, uma pasta também pode ser a própria `region/` ou uma pasta só com arquivos `r.X.Z.mca`. O layout 26.1+ (`dimensions/minecraft/overworld/region`) é reconhecido, na carga e na gravação. Só o overworld é lido.

**Arquivo único**: todos os blocos precisam estar na mesma região. Um mapa centrado em 0,0 ocupa quatro regiões: use uma pasta. O nome pode ser qualquer um para o motor, mas o vanilla e as ferramentas exigem `r.X.Z.mca` correspondente à posição.

**Pasta**: a `region/` anterior é renomeada para `region.old` (a `region.old` de antes é apagada) e o `level.dat` anterior é copiado para `level.dat_old`. A gravação é recusada se essas pastas tiverem algo além de `.mca` e `.mcc`. Um `level.dat` existente é mantido, só com o spawn atualizado; se não existir, é criado um mundo vazio (void), que o vanilla abre copiando a pasta para `saves/` ou como `world` de um servidor. Não salve duas vezes ao mesmo tempo no mesmo caminho.

Não grave por cima de um mundo vanilla que você queira manter: entidades, baús, biomas e tudo fora de y 0–255 se perdem, e da segunda gravação em diante a cópia original em `region.old` deixa de existir.

## Versão gravada
`DataVersion` **4189** (Minecraft 1.21.4). É uma versão que as ferramentas comuns conhecem, e versões mais novas convertem os chunks sozinhas. `grass` é gravado como `short_grass`.

Blocos posteriores à 1.21.4 são gravados com o nome atual: uma versão do vanilla (ou ferramenta) que não os conhece os transforma em ar.

## Versões lidas
- 1.18 até 26.x, inclusive a paleta compacta das 26.x.
- 1.13 a 1.17 (formato `Level`), com os renomes principais (`grass_path`, `sign`, `wall_sign`, `stone_slab`, `cauldron` com nível, muros). Outras mudanças de nome dessas versões podem cair em "desconhecido".
- Anteriores à 1.13 (IDs numéricos) são recusadas.

Compressão gzip, zlib ou nenhuma, inclusive chunks externos `.mcc`. LZ4 não é suportado.

## O que é preservado
- Todos os block states que o motor conhece, com suas propriedades.
- Spawn. Com posição exata enquanto o mundo for gravado pelo motor; depois de salvo pelo vanilla, vale o bloco do `level.dat`, sem pitch garantido. Um arquivo único guarda o spawn numa tag própria dentro dos chunks. Sem nenhuma informação, o spawn é o chão perto de 0,0.

## O que não é preservado
- **Altura**: o motor só tem y 0 a 255. O que o vanilla 1.18+ tem abaixo de 0 ou acima de 255 é descartado. Um mundo superplano vanilla (y -64 a -60) carrega **vazio**.
- Entidades, `entities/`, `poi/`.
- Block entities: conteúdo de baús e fornalhas, texto de placas, desenhos de estandartes, cabeças, blocos de comando etc. (o bloco em si fica).
- Biomas (grava-se `plains`), luz e heightmaps (o vanilla recalcula), ticks agendados, estruturas, tempo habitado, regras do mundo.
- Propriedades que o motor não tem (por exemplo `waterlogged` em folhas) ficam no padrão.
- Chunks que o vanilla não terminou de gerar são ignorados.
- Blocos desconhecidos (de mods ou mais novos que o motor) viram **pedra** e são contados.
- O bloco `icicle` (26.4+) não pode existir num mundo.

## Limites
A entrada é validada e um arquivo inválido ou truncado é recusado por inteiro, sem criar mundo. Constantes em `guilan/world/mca.go`.

| Item | Máximo |
|---|---|
| Arquivo de região | 512 MiB |
| Chunk descomprimido | 16 MiB |
| Total descomprimido por carga | 2 GiB |
| Elementos NBT por chunk | 2.097.152 |
| Seções 16x16x16 com blocos | 32.768 |
| Arquivos de região | 1024 |

Setores sobrepostos, posições fora do arquivo, índices fora da paleta e `xPos`/`zPos` incompatíveis com a posição no arquivo são erros.

## Testes feitos com o vanilla
- Um mundo com todos os estados, gravado pelo motor, foi aberto por um servidor Paper 26.3, convertido, regravado e relido: os estados voltaram iguais, exceto os blocos das versões 26.4+, que a 26.3 não tem.
- Mundos reais das versões 1.21.8 e 26.3 carregaram sem blocos desconhecidos.
