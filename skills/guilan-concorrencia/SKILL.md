---
name: guilan-concorrencia
description: Regras de goroutines, timers e trabalho lento no motor Guilan (Do, Post, Async, After, Every). Use ao escrever qualquer lógica de jogo em Guilan, ao acessar banco, HTTP ou disco, ao criar timers, ou quando houver data race, travamento ou TPS baixo.
---

# Concorrência no Guilan

É a parte que mais causa erro. Leia antes de escrever lógica.

## Modelo

- Cada **mundo** tem uma goroutine a 20 ticks por segundo (`server.TickRate`). Ela é dona dos blocos, entidades e jogadores dele.
- Um **coordenador** cuida de entradas, saídas e comandos do console.
- Um jogador pertence a um mundo por vez.

| Onde o código roda | Como mexer em jogador ou mundo |
|---|---|
| hook do mundo, comando de jogador, timer do mundo | direto, no **próprio** mundo |
| `PreJoin` e `Join` | coordenador; o jogador ainda não tem mundo (`p.World()` é nil) |
| comando vindo do console | coordenador (`c.Player == nil`) |
| goroutine sua, HTTP, outro mundo | `p.Do(fn)` ou `w.Post(fn)` |

Seguros de **qualquer** goroutine: `p.Message`, `Title`, `ActionBar`, `Send`, `Kick`, `Name`, `ID`, `World`, `GameMode`, `Ping`, `Value`, `SetValue`, `Transfer`, `Do`, `Async`; `s.Player`, `s.Players`, `s.Broadcast`, `s.SendAll`, `s.NewWorld`, `s.Snapshot`. O resto, inclusive todos os métodos de `Entity` (`Location`, `Health`, `SetVelocity`...), só na goroutine do mundo. Na dúvida, `go doc` diz "any goroutine".

## Levar trabalho ao dono

```go
func curar(s *server.Server, nick string) { // de qualquer goroutine
	if p := s.Player(nick); p != nil {
		p.Do(func() { p.SetHealth(20) }) // descartado se ele sair
	}
}

func avisarMundo(w *server.World) {
	w.Post(func() { w.Message(protocol.T("A partida vai começar.")) })
}
```

`Do` e `Post` não esperam o `fn` terminar. Não bloqueie um tick esperando o resultado deles: dois mundos esperando um pelo outro travam os dois.

## Trabalho lento

Banco, HTTP, disco e `time.Sleep` **nunca** num hook, comando ou timer. Use o pool:

```go
func consultarSaldo(p *server.Player, buscar func(context.Context, string) (int, error)) {
	nick := p.Name()
	ok := p.Async(func(ctx context.Context) func() {
		saldo, err := buscar(ctx, nick) // fora do tick: não toque no jogador aqui
		return func() {                 // de volta à goroutine do mundo dele
			if err != nil {
				p.Message(protocol.C("red", "Tente de novo."))
				return
			}
			p.Message(protocol.T("Saldo: " + strconv.Itoa(saldo)))
		}
	})
	if !ok { // pool cheio
		p.Message(protocol.C("red", "Servidor ocupado, tente de novo."))
	}
}
```

`s.Async(func(ctx))` é a versão sem jogador. Entregue o resultado com `p.Do`, `w.Post` ou `s.Post`.

## Timers

Em ticks: 20 é um segundo. `After` roda uma vez, `Every` repete; ambos devolvem a função que cancela.

```go
func contagem(w *server.World, segundos int, fim func()) { // goroutine do mundo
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

func setup(s *server.Server) error {
	w, err := s.NewWorld("spawn", world.NewFlat(16, 64))
	if err != nil {
		return err
	}
	s.Every(5*60*server.TickRate, func() { s.Broadcast(protocol.T("Bem-vindos!")) })
	s.Commands.Register(server.Command{Name: "iniciar", PlayerOnly: true, Run: func(c *server.CommandContext) {
		contagem(c.Player.World(), 5, func() { w.Message(protocol.C("green", "Já!")) })
	}})
	return nil
}
```

- `w.After`/`w.Every`: goroutine do mundo. Somem com o mundo.
- `p.After(ticks, fn)`: só roda se o jogador continuou **neste** mundo. Prefira-o para efeitos com prazo.
- `s.After`/`s.Every`: no coordenador. Chame no `Setup` ou de dentro dele.

## Estado do jogo

- Por jogador: `p.SetValue(chave{}, v)` e `p.Value(chave{})`, com uma struct vazia sua como chave. Some quando ele sai. O que você guarda num ponteiro continua sendo de uma goroutine só.
- Por mundo: `w.Value`, ou uma struct da partida que só os callbacks do mundo tocam. **Não precisa de mutex.**
- Compartilhado entre mundos (rankings, economia): `sync.Mutex` ou `atomic`.

## Erros comuns

- Guardar `*server.Player` num mapa global e ler `Location()` de um painel HTTP: data race. Use `p.Do` ou `s.Snapshot()`.
- Iterar jogadores de **outro** mundo com `s.Players()` e chamar métodos de entidade: só os seguros servem.
- Chamar `h.Stop` de dentro de um hook ou comando: trava. Faça em outra goroutine.
- Alterar um pacote depois de `Send`: ele é codificado em outra goroutine.

## Conferir

`go test -race ./...` com bots (`guilan-testes`). Um panic num tick é recuperado e registrado, e `Hooks.WorldPanic` avisa o jogo: procure no log, porque o servidor não cai.
