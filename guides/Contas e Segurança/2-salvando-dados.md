# 2. Salvando dados do jogador

`guilan/store` cuida do ciclo inteiro: carrega o registro na chegada, salva na saída e de tempos em tempos, escreve numa goroutine própria e tenta de novo enquanto o banco não aceitar. É o caminho preferível a usar o GORM na mão.

## Registro

```go
type Perfil struct {
	Nick   string `gorm:"primaryKey;size:16"`
	Moedas  int
	Visitas int
}

type chavePerfil struct{}

func perfilDe(p *server.Player) *Perfil {
	v, _ := p.Value(chavePerfil{}).(*Perfil)
	return v
}
```

## Ligar

`Bind` vai no `Setup`. `Loaded` e `Snapshot` rodam na goroutine do mundo do jogador.

```go
func persistir(s *server.Server, st *store.Store[Perfil]) *store.Players[Perfil] {
	return store.Bind(s, st, store.Binding[Perfil]{
		New: func(p *server.Player) Perfil { return Perfil{Nick: strings.ToLower(p.Name()), Moedas: 100} },
		Loaded: func(p *server.Player, r Perfil) {
			r.Visitas++
			p.SetValue(chavePerfil{}, &r)
			p.Message(protocol.T("Moedas: " + format.Short(int64(r.Moedas))))
		},
		Snapshot: func(p *server.Player) (Perfil, bool) {
			r := perfilDe(p)
			if r == nil {
				return Perfil{}, false // ainda não carregou: não salvar
			}
			return *r, true
		},
	})
}
```

O `store` guarda o que recebe: se o registro tiver mapas ou slices, devolva cópias em `Snapshot`.

## Abrir e fechar

```go
func iniciarPersistente(addr string) (parar func(), err error) {
	db, fechar, err := guilan.OpenDatabase(auth.DefaultDB(), 10*time.Second, slog.Default())
	if err != nil {
		return nil, err
	}
	banco, err := store.Gorm[Perfil](db, "nick") // cria ou atualiza a tabela
	if err != nil {
		fechar()
		return nil, err
	}
	st := store.Open(banco, nil)
	h, err := guilan.Start(guilan.Config{Addr: addr, Setup: func(s *server.Server) error {
		_, err := s.NewWorld("spawn", world.NewFlat(16, 64))
		perfis := persistir(s, st)
		s.Commands.Register(server.Command{Name: "comprar", Run: func(c *server.CommandContext) {
			p := c.Player
			if p == nil {
				return
			}
			if r := perfilDe(p); r != nil && r.Moedas >= 10 {
				r.Moedas -= 10
				perfis.Save(p) // compras: salve na hora
			}
		}})
		return err
	}})
	if err != nil {
		st.Close()
		fechar()
		return nil, err
	}
	return func() {
		h.Stop(protocol.T("Servidor desligado."), 5*time.Second)
		st.Close() // depois do Stop: escreve o que falta
		fechar()
	}, nil
}
```

Para trocar de processo sem queda, passe `perfis.Handover` a `Host.Drain` ([Vários servidores](../Partidas%20e%20Rede/2-varios-servidores.md)). Para outro armazenamento, implemente `store.Backend` (`Get` e `Put`).
