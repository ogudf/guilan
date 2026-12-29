# 3. Interface

## Texto

```go
func textos(p *server.Player) {
	p.Message(protocol.T("Simples"))
	p.Message(protocol.C("aqua", "Colorido"))
	p.Message(protocol.Join(protocol.C("gold", "Junto: "), protocol.T("cada parte com seu estilo")))
	p.Message(protocol.ParseMarkup("Marcação: [red:vermelho] e [green:verde]"))

	link := protocol.C("yellow", "[clique para /ajuda]").
		WithClick("run_command", "/ajuda").
		WithHover(protocol.T("Lista os comandos"))
	p.Message(link)

	negrito := protocol.T("Negrito")
	negrito.Bold = true
	p.Message(negrito)
}
```

Ações de clique: `run_command`, `suggest_command`, `open_url`. Texto vindo de um cliente deve passar por `Inert()` antes de ser mostrado a outros.

## Título, action bar, sons

```go
func anunciar(p *server.Player) {
	p.Title(protocol.C("green", "Vitória!"), protocol.T("+10 pontos"), 10, 60, 20) // ticks
	p.ActionBar(protocol.C("yellow", "Sequência: 3"))
	p.PlaySound(data.SoundEntityPlayerLevelup, p.Location().Vec3, 1, 1) // só ele ouve
}
```

`w.Sound(nome, pos, volume, tom)` toca para o mundo todo.

## Partículas

```go
func particulas(w *server.World, em protocol.Vec3) {
	w.Broadcast(&protocol.Particles{Name: data.ParticleFlame, Pos: em, Offset: protocol.Vec3{X: .5, Y: .5, Z: .5}, Count: 40})
	w.Broadcast(&protocol.Particles{Name: data.ParticleDust, Pos: em, Color: [3]float32{1, 0, 0}, Scale: 1.5, Count: 20})
	w.Broadcast(&protocol.Particles{Name: data.ParticleBlock, Pos: em, Block: mcdata.State(data.BlockStone), Count: 30})
}
```

## Boss bar

É um objeto compartilhado: mudou, muda para todos que a veem. Segura de qualquer goroutine.

```go
func barraDeTempo(s *server.Server, w *server.World) {
	barra := server.NewBossBar(protocol.T("Tempo restante"), server.BarGreen)
	barra.SetStyle(server.BarNotched10)
	s.Hooks.Join = append(s.Hooks.Join, barra.Add) // quem desconecta sai sozinho

	restante := 600
	w.Every(server.TickRate, func() {
		if restante == 0 {
			restante = 600
		}
		restante--
		barra.SetProgress(float32(restante) / 600)
		if restante < 60 {
			barra.SetColor(server.BarRed)
		} else {
			barra.SetColor(server.BarGreen)
		}
	})
}
```

## Tab: cabeçalho e rodapé

O servidor nunca envia tab, scoreboard nem times por conta própria: são pacotes do jogo.

```go
func cabecalho(p *server.Player, online int) {
	p.Send(&protocol.TabHeader{
		Header: protocol.C("gold", "Meu Servidor"),
		Footer: protocol.T("Online: " + strconv.Itoa(online)),
	})
}
```

## Scoreboard lateral

Crie o objetivo, mostre-o na posição 1 e envie as linhas. Maior `Value` fica em cima. Cada `Entry` é única e tem no máximo 40 caracteres; `§` + letra dá cor.

```go
type placar struct{ linhas []string }

func criarPlacar(p *server.Player) *placar {
	p.Send(&protocol.ScoreboardObjective{Name: "lado", Mode: 0, Title: protocol.C("yellow", "PLACAR"), HideNumbers: true})
	p.Send(&protocol.DisplayObjective{Position: 1, Name: "lado"})
	return &placar{}
}

func (b *placar) atualizar(p *server.Player, linhas ...string) {
	for _, velha := range b.linhas {
		p.Send(&protocol.UpdateScore{Entry: velha, Objective: "lado", Remove: true})
	}
	for i, l := range linhas {
		p.Send(&protocol.UpdateScore{Entry: l, Objective: "lado", Value: int32(len(linhas) - i)})
	}
	b.linhas = linhas
}
```

Remover e recriar todas as linhas pisca; em um placar que muda muito, envie só as que mudaram.

## Hologramas

```go
func holograma(w *server.World) {
	h := w.Spawn(server.NewHologram(protocol.Vec3{X: 2.5, Y: 66, Z: 2.5}, protocol.C("aqua", "Loja")))
	n := 0
	w.Every(server.TickRate, func() {
		n++
		h.SetText(protocol.T("Aberta há " + strconv.Itoa(n) + " s"))
	})
}
```

Para mostrar um holograma só a alguns, use `h.VisibleTo` ou `h.Hide(p)` / `h.Show(p)`.

## Resource packs

Clientes 1.17+ baixam o pacote da URL que você mandar; os mais antigos não recebem nada. `Hash` é o SHA-1 do arquivo (40 dígitos hexadecimais) e, com `Required`, recusar desconecta. A resposta chega como `ResourcePackStatus` em `Hooks.Packet`.

```go
func texturas(s *server.Server, url, sha1 string) {
	s.Hooks.Join = append(s.Hooks.Join, func(p *server.Player) {
		aviso := protocol.T("Este servidor usa texturas próprias.")
		p.Send(&protocol.ResourcePack{URL: url, Hash: sha1, Prompt: &aviso})
	})
	s.Hooks.Packet = append(s.Hooks.Packet, func(p *server.Player, pk protocol.Packet) bool {
		if r, ok := pk.(*protocol.ResourcePackStatus); ok {
			switch r.Status {
			case protocol.PackLoaded:
				p.Message(protocol.C("green", "Texturas carregadas."))
			case protocol.PackDeclined, protocol.PackFailed:
				p.Message(protocol.C("red", "Você está sem as texturas."))
			}
		}
		return true
	})
}
```

`ResourcePack.ID` identifica o pacote para retirá-lo com `ResourcePackRemove` (1.20.3+; antes disso ele fica até outro substituir).

Se você serve o arquivo na mesma máquina, `p.Address()` devolve o host e a porta que o cliente digitou para conectar, útil para montar a URL (`""` para jogadores virtuais).

## Juntando

```go
func setupInterface(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(32, 64))
	if err != nil {
		return err
	}
	barraDeTempo(s, w)
	s.Hooks.Join = append(s.Hooks.Join, func(p *server.Player) {
		p.Do(func() {
			textos(p)
			anunciar(p)
			cabecalho(p, len(s.Players()))
			criarPlacar(p).atualizar(p, "§7Kills: §f0", "§7Mortes: §f0")
			particulas(p.World(), p.Location().Add(protocol.Vec3{X: 2, Y: 1}))
		})
	})
	texturas(s, "https://exemplo.com/texturas.zip", strings.Repeat("0", 40))
	holograma(w) // Setup roda antes do Start, então ainda ninguém mais usa w
	return nil
}
```
