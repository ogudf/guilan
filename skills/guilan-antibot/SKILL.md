---
name: guilan-antibot
description: Proteger um servidor Guilan contra ataques de bots, inundação de conexões e spam (Config.AntiBot). Use antes de abrir ao público, durante um ataque, ao ajustar limites por IP ou quando jogadores legítimos ou bots de teste são barrados.
---

# Antibot

```go
func config() antibot.Config { // lida a cada uso: pode mudar com o servidor no ar
	c := antibot.DefaultConfig()
	c.ConnPerIP = 4 // casas e escolas dividem o IP
	c.BanTime = 10 * time.Minute
	return c
}

func iniciar(addr string, setup func(*server.Server) error) (*guilan.Host, error) {
	h, err := guilan.Start(guilan.Config{Addr: addr, Setup: setup, AntiBot: config})
	if err != nil {
		return nil, err
	}
	h.Server.Commands.Register(server.Command{Name: "ataque", OpOnly: true, Help: "/ataque <ligar|auto>",
		Run: func(c *server.CommandContext) {
			modo := antibot.Auto
			if c.Line == "ligar" {
				modo = antibot.ForceOn
			}
			h.Guard.SetMode(modo)
			st := h.Guard.Stats()
			c.Reply(protocol.T(fmt.Sprintf("em ataque: %t, recusados: %d, bloqueados: %d", st.Attack, st.Refused, len(st.Blocked))))
		}})
	return h, nil
}
```

## O que faz

- Limita conexões, pings, logins e registros por IP, e logins no total.
- **Modo de ataque** automático: exige que o cliente tenha visto o servidor na lista e reconecte.
- Verificação de queda: o cliente novo cai numa sala à parte; bot simples não simula física.
- Vigia o movimento durante o jogo: quem flutua ou nunca manda posição sai.
- Barra contas diferentes que mandam o mesmo texto.

## Ajustes

Zero num campo numérico desliga aquele limite. Comece do `DefaultConfig` e mude só o necessário.

| Sintoma | Campo |
|---|---|
| escola ou lan house barrada | `ConnPerIP`, `ConnRate`, `LoginRate` |
| evento com muita gente entrando junto | `AttackLogins`, `GlobalLoginRate` |
| jogador preso pelo jogo é expulso | informe o voo em `Config.Movement` |
| bots de teste não entram | `c.Allow = antibot.DefaultAllow()` |

## Cuidados

- `Allow` vazio por padrão: nem `localhost` é isento. `DefaultAllow()` isenta a rede local; use **só** em teste, ou se não houver proxy na mesma máquina.
- Atrás de um proxy ou túnel todos têm o mesmo IP: os limites por IP barram todo mundo.
- Hooks rodam também na sala de verificação: filtre com `guilan.InVerify(w)`.
- Isto cuida da aplicação. Um ataque que enche a sua banda precisa ser barrado antes, pela hospedagem ou por um filtro de DDoS de rede.
- Junte com contas: o antibot não impede que alguém use o nick alheio.
