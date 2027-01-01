---
name: guilan-atualizar-sem-queda
description: Trocar a versão de um servidor Guilan no ar sem desconectar os jogadores (ReusePort, Drain e transferência). Use ao planejar deploy, reinício sem queda ou migração de jogadores para outro processo.
---

# Atualizar sem derrubar

1. O processo novo sobe na **mesma porta**, com `ReusePort: true` nos dois.
2. O antigo chama `Drain`: para de aceitar conexões e manda cada cliente reconectar, caindo no novo.
3. O antigo chama `Stop` e sai.

```go
func iniciar(addr string, setup func(*server.Server) error) (*guilan.Host, error) {
	// A chave que identifica itens disfarçados para clientes antigos. Antes do primeiro Start.
	if err := guilan.LoadItemKey("item.key"); err != nil {
		return nil, err
	}
	return guilan.Start(guilan.Config{Addr: addr, ReusePort: true, Setup: setup})
}

// salvo devolve true quando o progresso do jogador já está gravado.
func esperarTroca(h *guilan.Host, salvo func(*server.Player) bool, parar <-chan os.Signal) {
	trocar := make(chan os.Signal, 1)
	signal.Notify(trocar, syscall.SIGUSR1)
	select {
	case <-trocar:
		ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancelar()
		h.Drain(ctx, salvo) // com store: perfis.Handover
		h.Stop(protocol.T("Servidor atualizado, entre de novo."), 5*time.Second)
	case <-parar:
		h.Stop(protocol.T("Servidor desligado."), 5*time.Second)
	}
}
```

Roteiro:

```sh
go build -o meujogo.novo .
ANTIGO=$(pgrep -x meujogo)
mv meujogo.novo meujogo && ./meujogo &   # sobe ao lado do antigo
# espere o log dizer que está ouvindo, e só então:
kill -USR1 "$ANTIGO"
```

## Cuidados

- Clientes **anteriores à 1.20.5** não aceitam transferência: ficam no antigo até saírem ou o prazo do `Drain` acabar.
- `SIGUSR1` e `ReusePort` são de Linux. Sem `ReusePort`, o novo subiria **em outra porta** sem avisar.
- `TransferAddr` informa o endereço público se ele não for o que o cliente digitou.
- Com `store`, passe `perfis.Handover`. Sem isso, o novo processo pode ler dados velhos. `Binding.Busy` segura quem está em combate.
- Mundos, baús, partidas em andamento e itens no chão ficam no processo antigo. Combine com o fim da partida.
- Migração de banco tem de servir aos dois códigos enquanto convivem: só acrescente colunas.
- Ensaie com `testbot` e com um cliente real antes do primeiro uso em produção.

Se uma queda de segundos é aceitável, um reinício comum com aviso é bem mais simples.
