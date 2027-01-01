# 1. Colocar no ar

## Antes de abrir ao público

- [ ] `Config.Accounts` ligado, ou o servidor fechado a conhecidos. Sem contas, **qualquer um entra com o nick do admin** ([Contas](../Contas%20e%20Seguran%C3%A7a/1-contas-e-protecao.md)).
- [ ] Senha do banco fora do código e diferente da padrão; PostgreSQL só em `127.0.0.1`.
- [ ] `AntiBot` e `AntiCheat` ligados, sem um `DefaultAllow()` esquecido do teste.
- [ ] `server.Options.MaxPlayers` definido: o de `mcnet.Options` é só exibição.
- [ ] `OnePerIP` decidido de propósito.
- [ ] [Painel HTTP](../Testes%20e%20Protocolo/3-monitoramento.md) só em `127.0.0.1`.
- [ ] `h.Stop` chamado no SIGTERM, e `store.Close` depois dele.
- [ ] `go vet ./...` e `go test -race ./...` passam.
- [ ] Testado com o cliente real, ao menos na versão mais antiga e na mais nova que você anuncia.

Com a porta ocupada, o motor abre na seguinte sem erro. Em produção, falhe de propósito:

```go
// Falha de propósito se a porta pedida não foi a obtida.
func conferirPorta(h *guilan.Host, querida string) error {
	_, obtida, err := net.SplitHostPort(h.Addr())
	if err != nil {
		return err
	}
	if obtida != querida {
		h.Stop(protocol.T("Porta errada."), time.Second)
		return fmt.Errorf("porta %s ocupada: abriu em %s", querida, obtida)
	}
	return nil
}
```

## Compilar

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o meujogo .
```

Sai um binário só. Leve junto os mapas, o `.env` e, se usa `guilan.LoadItemKey`, o `item.key`. Versione o `go.sum`.

## systemd

```ini
[Unit]
Description=Meu jogo
After=network-online.target postgresql.service
Wants=network-online.target

[Service]
User=meujogo
WorkingDirectory=/opt/meujogo
EnvironmentFile=/etc/meujogo.env
ExecStart=/opt/meujogo/meujogo
Restart=on-failure
RestartSec=5
KillSignal=SIGTERM
TimeoutStopSec=60
NoNewPrivileges=true
ProtectSystem=strict
ReadWritePaths=/opt/meujogo

[Install]
WantedBy=multi-user.target
```

O `systemd` não oferece terminal, então não há onde digitar `setadmin`: defina o primeiro admin em `moderation.Config.Operators` ou rode uma vez à mão.

```sh
sudo chmod 600 /etc/meujogo.env
sudo systemctl enable --now meujogo
journalctl -u meujogo -f
```

## Docker

```dockerfile
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /meujogo .

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /meujogo /app/meujogo
EXPOSE 25565
ENTRYPOINT ["/app/meujogo"]
```

Ponha mapas e dados num volume. Com a rede padrão do Docker, o servidor pode ver o IP da ponte no lugar do IP do jogador, o que confunde o antibot: confira no log e, se for o caso, use `--network host`.

## Rede

- Abra só a porta do jogo (TCP 25565).
- Domínio sem porta: um registro `A` para o IP e, se a porta não for 25565, um `SRV` em `_minecraft._tcp`.
- Em casa, redirecione a porta no roteador. Sob CGNAT não funciona: use um VPS.
- Não há suporte a PROXY protocol: túneis e proxies escondem o IP do jogador.

## Backup

Banco (`pg_dump`), pasta dos mundos e `item.key`. Ensaie a restauração uma vez.

Para trocar de versão sem derrubar ninguém, veja [Atualizar sem derrubar](../Partidas%20e%20Rede/2-varios-servidores.md#atualizar-sem-derrubar).
