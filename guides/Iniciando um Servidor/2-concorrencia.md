# 2. Concorrência

Leia antes de escrever qualquer lógica.

- Cada **mundo** tem uma goroutine, a 20 ticks por segundo (`server.TickRate`). Ela é dona dos blocos, entidades e jogadores dele.
- Um **coordenador** cuida de entradas, saídas e comandos do console.
- Um jogador pertence a um mundo por vez.

| Onde você está | Como tocar em um jogador ou mundo |
|---|---|
| hook do mundo, comando de jogador, timer do mundo | direto |
| qualquer outro lugar | `p.Do(fn)` ou `w.Post(fn)` |

Os métodos de `Player` marcados "any goroutine" no `go doc` (`Message`, `Title`, `Send`, `Kick`, `Name`, `World`, `Value`...) podem ser chamados de onde for. Os de `Entity` (embutida em `Player`) não.

## Levar trabalho para o dono

```go
// Chamada de uma goroutine sua (HTTP, Discord, painel...).
func curar(s *server.Server, nick string) {
	p := s.Player(nick)
	if p == nil {
		return
	}
	p.Do(func() { p.SetHealth(20) }) // descartado se o jogador sair
}

func avisarMundo(w *server.World) {
	w.Post(func() { w.Message(protocol.T("A partida vai começar.")) })
}
```

## Trabalho lento

Nunca bloqueie um tick: banco, HTTP e disco vão para o pool.

```go
// work roda no pool; o que ele devolve roda no mundo do jogador.
func consultarSaldo(p *server.Player) {
	ok := p.Async(func(ctx context.Context) func() {
		select { // no lugar da consulta real
		case <-time.After(time.Second):
		case <-ctx.Done():
			return nil
		}
		saldo := 150
		return func() { p.Message(protocol.T("Saldo: " + strconv.Itoa(saldo))) }
	})
	if !ok {
		p.Message(protocol.C("red", "Servidor ocupado, tente de novo."))
	}
}
```

`s.Async(func(ctx))` é a versão sem jogador; entregue o resultado com `p.Do`, `w.Post` ou `s.Post`.

## Timers

Em ticks. `After` uma vez, `Every` repetindo; ambos devolvem a função que cancela. Os de `World` rodam na goroutine do mundo; os de `Server`, no coordenador (chame em `Setup` ou de dentro dele).

```go
func contagem(w *server.World, segundos int, fim func()) {
	var cancelar func()
	cancelar = w.Every(server.TickRate, func() {
		if segundos == 0 {
			cancelar()
			fim()
			return
		}
		for _, p := range w.Players() {
			p.ActionBar(protocol.C("yellow", "Começa em "+strconv.Itoa(segundos)))
		}
		segundos--
	})
}

func setupConcorrencia(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(16, 64))
	if err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	// Coordenador: aviso global a cada 5 minutos.
	s.Every(5*60*server.TickRate, func() { s.Broadcast(protocol.T("Bem-vindos!")) })
	s.Commands.Register(server.Command{Name: "iniciar", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			contagem(c.Player.World(), 5, func() { w.Message(protocol.C("green", "Já!")) })
		}
	}})
	s.Commands.Register(server.Command{Name: "saldo", Run: func(c *server.CommandContext) {
		if c.Player != nil {
			consultarSaldo(c.Player)
		}
	}})
	s.Commands.Register(server.Command{Name: "curar", Run: func(c *server.CommandContext) {
		if len(c.Args) == 1 {
			curar(c.Server, c.Args[0])
			avisarMundo(w)
		}
	}})
	return nil
}
```

## Regras

1. Registre hooks em `Setup`, uma vez só (não a cada partida). `Add` também pode ser chamado com o servidor no ar, de qualquer goroutine, e devolve a função que remove.
2. Não modifique um pacote depois de enviado: ele é codificado em outra goroutine.
3. Estado por jogador: `p.SetValue(chave{}, v)` e `p.Value(chave{})`, seguros de qualquer goroutine. Estado por mundo: `w.Value`, na goroutine do mundo.
4. Um panic num tick é recuperado e logado; `Hooks.WorldPanic` avisa o jogo.
5. Rode os testes com `go test -race`.
