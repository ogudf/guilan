# cmd/guilan

O menor servidor completo feito com o motor, para servir de ponto de partida: um mundo plano, o comando `/ola`, baús, itens no chão, antibot e anticheat. Quem entra recebe criativo e alguns blocos para testar os recipientes.

```sh
go run ./cmd/guilan -addr :25565 -admin SeuNick
```

`-admin` libera o `/build` para um nick. Como não há senha, qualquer um pode usar esse nick: só para testes.

O terminal aceita comandos; `parar` desliga.
