---
name: guilan-producao
description: Colocar um servidor Guilan no ar com segurança, com compilação, systemd ou Docker, firewall, backup, desligamento limpo e lista de conferência. Use ao fazer deploy, hospedar num VPS ou revisar se o servidor está pronto para o público.
---

# Produção

## Antes de abrir ao público

- [ ] `Config.Accounts` ligado, ou o servidor fechado a conhecidos. Sem contas, **qualquer um entra com o nick do admin** (`guilan-contas`).
- [ ] Senha do banco fora do código e diferente da padrão; PostgreSQL só em `127.0.0.1`.
- [ ] `AntiBot` e `AntiCheat` ligados, sem `DefaultAllow()` esquecido do teste.
- [ ] `server.Options.MaxPlayers` definido: o de `mcnet.Options` é só exibição.
- [ ] `OnePerIP` decidido de propósito.
- [ ] Painel HTTP e pprof só em `127.0.0.1`.
- [ ] `h.Stop` chamado no SIGTERM, e `store.Close` depois dele.
- [ ] O log mostra a porta esperada: com ela ocupada, o motor usa a seguinte **sem erro**.
- [ ] `go vet ./...` e `go test -race ./...` passam.
- [ ] Testado com cliente real, no mínimo na versão mais antiga e na mais nova que você anuncia.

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

Um binário só. Leve junto os mapas, `item.key` e o `.env`. Versione `go.sum` e fixe a versão do motor no `go.mod`.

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

O `systemd` não oferece terminal. `server.Console` aceita isso e o servidor segue no ar, mas não há onde digitar `setadmin`: para o primeiro admin, use `moderation.Config.Operators` ou rode uma vez à mão.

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

Mapas e dados num volume. Publicada com a rede padrão do Docker, a porta pode mostrar o IP da ponte no lugar do IP do jogador, o que confunde o antibot: confira no log, e use `--network host` se for o caso.

## Rede

- Abra só a porta do jogo (TCP 25565).
- Domínio sem porta: registro `A` para o IP e, se a porta não for 25565, um `SRV` `_minecraft._tcp`.
- Em casa, redirecione a porta no roteador. Sob CGNAT não funciona: use um VPS.
- Não há suporte a PROXY protocol: túneis e proxies escondem o IP do jogador.

## Backup

Banco (`pg_dump`), pasta dos mundos, `item.key`. Ensaie a restauração uma vez.

Atualizar sem derrubar ninguém: `guilan-atualizar-sem-queda`. Acompanhar: `guilan-monitoramento`.
