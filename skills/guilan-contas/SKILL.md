---
name: guilan-contas
description: Login e contas num servidor Guilan (Config.Accounts), com verificação de contas originais na Mojang, /registrar e /login para as demais e PostgreSQL. Use antes de abrir um servidor ao público, ao tratar quem ainda não logou ou ao configurar o banco das contas.
---

# Contas

Sem isto, **qualquer pessoa entra com qualquer nick, inclusive o do admin**. É obrigatório em servidor público.

Originais são verificados pela Mojang; os demais passam por uma sala com `/registrar`, `/login` e `/senha`, com 60 s de prazo. Precisa de PostgreSQL.

```go
func iniciar(addr string, setup func(*server.Server) error) (*guilan.Host, error) {
	porta, err := strconv.Atoi(cmp.Or(os.Getenv("DB_PORT"), "5432"))
	if err != nil {
		return nil, err
	}
	return guilan.Start(guilan.Config{
		Addr:  addr,
		Setup: setup,
		Accounts: &guilan.Accounts{
			DB: auth.DBConfig{ // nunca deixe a senha no código
				Host:     cmp.Or(os.Getenv("DB_HOST"), "localhost"),
				Port:     porta,
				User:     os.Getenv("DB_USER"),
				Password: os.Getenv("DB_PASS"),
				Database: cmp.Or(os.Getenv("DB_NAME"), "meujogo"),
			},
			Online: true, // verifica nicks originais
			Admitted: func(p *server.Player) { // passou pelo login; ainda vai ao mundo padrão
				p.Message(protocol.C("green", "Conta confirmada."))
			},
			CanChangeSkin: func(p *server.Player) bool { return p.GameMode() != protocol.Spectator },
		},
	})
}

func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		return err
	}
	tablist.Attach(s, tablist.Options{})
	s.Hooks.EnterWorld.Add(server.Pass2(func(p *server.Player, w *server.World) {
		if guilan.InLogin(w) || guilan.InVerify(w) {
			return // ainda não provou quem é
		}
		if p.Online() {
			p.Message(protocol.T("Conta original verificada."))
		}
	}))
	return nil
}
```

## Regras

- `Hooks.Join` roda **antes** do login. Carregue dados e dê itens em `EnterWorld`, com o filtro acima. `store.Bind` já faz isso.
- O banco conecta em segundo plano. Fora do ar, o servidor sobe mesmo assim; `<-h.AccountsReady()` avisa quando ficou pronto. Sem `Accounts` esse canal nunca fecha: não espere nele.
- `h.DB()` é o GORM das contas, nil enquanto não conecta. Pode ter tabelas do jogo (`guilan-salvar-dados`).
- `auth.DefaultDB()` usa `localhost:5432` com usuário e senha padrão: só para desenvolvimento.
- Nunca registre no log as linhas de `/login` e `/registrar`. Num comando seu com senha, `Secret: true`.
- `Accounts.Room` troca a sala de login por um mapa seu; precisa ser um mundo **novo** a cada `Start`.
- A chave de progresso é o nick em minúsculas ou `p.ID()`. Escolha uma e mantenha.

## PostgreSQL para desenvolver

```sh
docker run -d --name pg -p 127.0.0.1:5432:5432 -e POSTGRES_USER=jogo -e POSTGRES_PASSWORD=troque -e POSTGRES_DB=meujogo postgres:17
export DB_USER=jogo DB_PASS=troque
```
