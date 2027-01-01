---
name: guilan-salvar-dados
description: Guardar progresso de jogadores (moedas, nível, inventário) em PostgreSQL com o pacote store do Guilan, sem travar o tick. Use ao persistir qualquer dado, criar economia, salvar inventário ou quando o progresso se perde ao sair ou reiniciar.
---

# Salvar dados

`store` carrega o registro na chegada, grava na saída e a cada 30 s, numa goroutine própria, e tenta de novo se o banco falhar. Prefira-o a chamar o GORM na mão.

```go
type Perfil struct {
	Nick    string `gorm:"primaryKey;size:16"`
	Moedas  int
	Visitas int
	Itens   []items.Saved `gorm:"serializer:json"`
}

type chavePerfil struct{}

// nil enquanto carrega.
func perfilDe(p *server.Player) *Perfil {
	r, _ := p.Value(chavePerfil{}).(*Perfil)
	return r
}

func persistir(s *server.Server, st *store.Store[Perfil]) *store.Players[Perfil] {
	return store.Bind(s, st, store.Binding[Perfil]{
		New: func(p *server.Player) Perfil { return Perfil{Nick: strings.ToLower(p.Name()), Moedas: 100} },
		Loaded: func(p *server.Player, r Perfil) { // goroutine do mundo
			r.Visitas++
			p.SetValue(chavePerfil{}, &r)
			for i, v := range r.Itens {
				if it, ok := items.Load(v); ok {
					p.Inventory().Set(i, it)
				}
			}
		},
		Snapshot: func(p *server.Player) (Perfil, bool) {
			r := perfilDe(p)
			if r == nil {
				return Perfil{}, false // não carregou: gravar agora apagaria tudo
			}
			copia := *r
			copia.Itens = make([]items.Saved, server.SlotOffhand+1) // slice novo a cada vez
			for i := server.SlotHelmet; i <= server.SlotOffhand; i++ {
				if it := p.Inventory().Get(i); !it.Empty() {
					copia.Itens[i] = items.Save(it)
				}
			}
			return copia, true
		},
	})
}

func iniciar(addr string, banco auth.DBConfig) (parar func(), err error) {
	db, fechar, err := guilan.OpenDatabase(banco, 10*time.Second, slog.Default()) // cria o banco se faltar
	if err != nil {
		return nil, err
	}
	tabela, err := store.Gorm[Perfil](db, "nick") // cria ou atualiza a tabela
	if err != nil {
		fechar()
		return nil, err
	}
	st := store.Open(tabela, nil)
	h, err := guilan.Start(guilan.Config{Addr: addr, Setup: func(s *server.Server) error { return montar(s, st) }})
	if err != nil {
		st.Close()
		fechar()
		return nil, err
	}
	return func() { // nesta ordem
		h.Stop(protocol.T("Servidor desligado."), 5*time.Second)
		st.Close() // escreve o que falta
		fechar()
	}, nil
}

func montar(s *server.Server, st *store.Store[Perfil]) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(16, 64)); err != nil {
		return err
	}
	perfis := persistir(s, st)
	s.Commands.Register(server.Command{Name: "comprar", PlayerOnly: true, Run: func(c *server.CommandContext) {
		r := perfilDe(c.Player)
		if r == nil {
			c.Reply(protocol.T("Carregando seus dados..."))
			return
		}
		if r.Moedas < 10 {
			c.Reply(protocol.C("red", "Moedas insuficientes."))
			return
		}
		r.Moedas -= 10
		c.Player.Inventory().Add(protocol.Stack(mcdata.ItemID(data.ItemApple), 1))
		perfis.Save(c.Player) // compra: grave na hora
	}})
	return nil
}
```

## Regras

- `Snapshot` devolve cópia: mapas e slices **novos**. O `store` lê o valor em outra goroutine.
- Trate `perfilDe(p) == nil` em todo lugar: entre a chegada e a carga existe um intervalo.
- Com inventário salvo, não limpe o inventário em `EnterWorld` depois da carga. `Binding.World` diz em que mundos o registro vale; use-o para deixar partidas de fora.
- O registro é carregado ao entrar num mundo do jogo e gravado ao sair dele.
- Itens por `items.Save`, nunca por ID numérico. Blocos por `mcdata.Spec`.
- Troca entre dois jogadores: os dois no mesmo mundo, mude os dois registros no mesmo callback e salve os dois.
- Crédito a quem está **offline**: escreva no banco com uma atualização atômica (`SET moedas = moedas + ?`), nunca lendo e regravando o registro.

## Sem PostgreSQL

Implemente `store.Backend[T]`. Um arquivo JSON por jogador basta para servidor pequeno:

```go
type pastaJSON[T any] struct{ dir string }

func (b pastaJSON[T]) caminho(chave string) string {
	return filepath.Join(b.dir, filepath.Base(chave)+".json")
}

func (b pastaJSON[T]) Get(chave string) (v T, achou bool, err error) {
	dados, err := os.ReadFile(b.caminho(chave))
	if errors.Is(err, fs.ErrNotExist) {
		return v, false, nil
	}
	if err != nil {
		return v, false, err
	}
	return v, true, json.Unmarshal(dados, &v)
}

func (b pastaJSON[T]) Put(chave string, v T) error {
	dados, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := b.caminho(chave) + ".tmp"
	if err := os.WriteFile(tmp, dados, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, b.caminho(chave)) // nunca deixa arquivo pela metade
}

func setup(s *server.Server) error {
	dir := filepath.Join(os.TempDir(), "meujogo-perfis") // troque por "dados/perfis"
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return montar(s, store.Open[Perfil](pastaJSON[Perfil]{dir}, nil)) // guarde o store e feche-o após h.Stop
}
```

## Conferir

Entre, ganhe algo, saia, entre: o valor volta? Repita reiniciando o processo. Depois derrube o banco, jogue e religue: nada pode se perder.
