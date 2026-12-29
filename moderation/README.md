# moderation

Cargos (console, admin, mod) e punições, sempre ligados. Ninguém pune um cargo igual ou acima do seu.

Comandos: `/banir`, `/desbanir`, `/kick`, `/warn`, `/mutar`, `/desmutar`, `/historico` para a equipe; `/setmod` para admins; `/setadmin` só no console.

Punições valem na hora e são gravadas quando o banco responde. Remover uma só a marca como removida, para continuar no histórico. Sem banco (nem `Accounts`, nem um configurado em `Config.Roles`), tudo se perde ao reiniciar.

No código, pergunte por `Host.Roles.IsAdmin` ou `IsStaff`.
