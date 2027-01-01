---
name: guilan-moderacao
description: Cargos (admin, mod), banimento, mute, avisos e histórico no motor Guilan, por comando e por código. Use ao definir administradores, restringir comandos à equipe, punir pelo código ou ligar as punições ao seu banco.
---

# Moderação

Ligada por padrão. Cargos: jogador < mod < admin < console.

| Comando | Quem |
|---|---|
| `/kick`, `/banir`, `/desbanir`, `/warn`, `/mutar`, `/desmutar`, `/historico` | mods e admins |
| `/setmod` | admins |
| `/setadmin` | só o console |

**Primeiro admin**: no terminal do servidor, `setadmin SeuNick`.

```go
func iniciar(addr string, donos []string) (*guilan.Host, error) {
	roles := moderation.New(moderation.Config{
		Operators: func() []string { return donos }, // admins fixos, mesmo sem banco
	})
	return guilan.Start(guilan.Config{Addr: addr, Roles: roles, Setup: func(s *server.Server) error {
		if _, err := s.NewWorld("spawn", world.NewFlat(16, 64)); err != nil {
			return err
		}
		s.Commands.Register(server.Command{Name: "equipe", Allow: roles.IsStaff, Run: func(c *server.CommandContext) {
			c.Reply(protocol.T("Área da equipe."))
		}})
		s.Commands.Register(server.Command{Name: "msg", PlayerOnly: true, Run: func(c *server.CommandContext) {
			// O mute automático só cobre o chat: confira nos seus comandos de mensagem.
			if _, mutado := roles.Active(moderation.KindMute, c.Player.Name()); mutado {
				c.Reply(protocol.C("red", "Você está mutado."))
				return
			}
			// ... entregar a mensagem
		}})
		return nil
	}})
}

// Punir pelo código. Duração 0 é permanente.
func banirPorFraude(h *guilan.Host, nick string) error {
	_, err := h.Roles.Punish(moderation.KindBan, nick, "fraude na loja", "sistema", 7*24*time.Hour)
	return err
}

func perdoar(h *guilan.Host, nick string) bool {
	return h.Roles.Revoke(moderation.KindBan, nick, "sistema")
}
```

## Onde fica gravado

| Configuração | Cargos e punições |
|---|---|
| `Config.Accounts` | no banco das contas |
| `moderation.Config.DB` | no PostgreSQL informado |
| `moderation.Config.Save` e `Roles.Load` | no seu armazenamento; `Save` não pode bloquear |
| nada | em memória: **somem ao reiniciar** |

## Cuidados

- Sem contas verificadas, cargo por nick não protege nada: qualquer um entra como você. Use `guilan-contas`.
- Banimento é por nick. Para barrar a rede: `h.Guard.Ban(ip, duração)` (`guilan-antibot`).
- Com `moderation.Config.Mute` preenchido, aplicar o mute passa a ser **seu** em todo lugar. Deixe nil se não precisa.
- Comando de equipe: `OpOnly` é só admin; para mods, `Allow: roles.IsStaff`.
- `NoModeration: true` tira os comandos e as punições; os cargos continuam.
- `h.Roles` existe depois do `Start`. No `Setup`, use o `roles` que você criou, como acima.
