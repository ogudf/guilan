---
name: guilan-textos
description: Mensagens, cores, títulos, action bar, textos clicáveis e traduções do cliente no motor Guilan (protocol.Text). Use ao mostrar qualquer texto a jogadores, criar links ou botões no chat ou usar códigos de cor com § ou &.
---

# Textos

Todo texto é um `protocol.Text`.

```go
func textos(p *server.Player) {
	p.Message(protocol.T("Simples"))
	p.Message(protocol.C("aqua", "Colorido"))
	p.Message(protocol.C("#ff8800", "Cor hexadecimal"))
	p.Message(protocol.Join(protocol.C("gold", "Junto: "), protocol.T("cada parte com seu estilo")))
	p.Message(protocol.ParseMarkup("Marcação: [red:vermelho] e [green:verde]"))

	titulo := protocol.C("yellow", "Negrito")
	titulo.Bold = true
	p.Message(titulo)

	// Botão no chat.
	p.Message(protocol.C("green", "[ENTRAR NA ARENA]").
		WithClick("run_command", "/arena").
		WithHover(protocol.T("Clique para entrar")))
}

func avisos(p *server.Player) {
	p.Title(protocol.C("green", "Vitória!"), protocol.T("+10 pontos"), 10, 60, 20) // ticks: surgir, ficar, sumir
	p.ActionBar(protocol.C("yellow", "Sequência: 3"))                              // some em uns 3 s; reenvie para manter
}

func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(16, 64)); err != nil {
		return err
	}
	s.Commands.Register(server.Command{Name: "textos", PlayerOnly: true, Run: func(c *server.CommandContext) {
		textos(c.Player)
		avisos(c.Player)
	}})
	return nil
}
```

## Referência

| Preciso | Uso |
|---|---|
| uma cor | `protocol.C("red", "x")` |
| partes diferentes | `protocol.Join(a, b, c)` |
| marcação em configuração sua | `protocol.ParseMarkup` |
| clique | `WithClick("run_command" ou "suggest_command" ou "open_url", valor)` |
| balão ao passar o mouse | `WithHover(texto)` |
| URLs clicáveis | `protocol.Linkify(texto)` |
| sem estilo | `t.Plain()` |
| nome no idioma do cliente | `protocol.Text{Translate: "item.minecraft.apple"}` |

Cores: `black`, `dark_blue`, `dark_green`, `dark_aqua`, `dark_red`, `dark_purple`, `gold`, `gray`, `dark_gray`, `blue`, `green`, `aqua`, `red`, `light_purple`, `yellow`, `white`.

## Regras

- **Texto vindo de jogador** vai em `protocol.T`. Não o passe por `ParseMarkup`, e use `.Inert()` num `Text` recebido de fora, ou ele pode carregar cliques que rodam comandos em nome de quem clica.
- Códigos `§c` e `&c` do Bukkit: prefira `C`. Ao migrar mensagens, converta para a marcação `[red:...]`.
- Nome e descrição de item aparecem em itálico por padrão: use `NoItalic = true`.
- Cor hexadecimal só existe na 1.16+; clientes antigos veem uma aproximação.
- Na 1.7 não há título nem action bar. Não ponha informação essencial só ali.
- Mensagem repetida a cada tick enche o chat: `p.Notice(chave, ticks, texto)`.
