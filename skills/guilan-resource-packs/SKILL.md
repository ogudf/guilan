---
name: guilan-resource-packs
description: Enviar e exigir pacotes de texturas (resource pack) num servidor Guilan. Use ao distribuir texturas, modelos ou sons próprios, tornar o pacote obrigatório, trocar de pacote por mundo ou diagnosticar falha no download.
---

# Resource packs

Você hospeda um `.zip` em HTTP(S) e o servidor manda a URL e o SHA-1.

```sh
sha1sum texturas.zip    # os 40 dígitos hexadecimais vão em Hash
```

```go
var texturas = protocol.ResourcePack{
	URL:  "https://exemplo.com/texturas.zip",
	Hash: strings.Repeat("0", 40), // troque pelo SHA-1 do arquivo
}

// Obrigatório: recusar ou falhar desconecta com o motivo.
func obrigatorio(s *server.Server) {
	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		p.RequirePack(texturas, protocol.C("red", "Este servidor precisa das texturas."))
	}))
}

// Opcional: o jogo segue e reage à resposta.
func setup(s *server.Server) error {
	if _, err := s.NewWorld("spawn", world.NewFlat(16, 64)); err != nil {
		return err
	}
	s.Hooks.Join.Add(server.Pass(func(p *server.Player) {
		pacote := texturas // cópia: não altere um pacote depois de enviar
		aviso := protocol.T("Este servidor usa texturas próprias.")
		pacote.Prompt = &aviso
		p.Send(&pacote)
	}))
	s.Hooks.Packet.Add(func(p *server.Player, pk protocol.Packet) bool {
		if r, ok := pk.(*protocol.ResourcePackStatus); ok {
			switch r.Status {
			case protocol.PackLoaded:
				p.Message(protocol.C("green", "Texturas carregadas."))
			case protocol.PackDeclined, protocol.PackFailed:
				p.Message(protocol.C("red", "Você está sem as texturas."))
			}
		}
		return true
	})
	return nil
}
```

## Detalhes

- `ID` identifica o pacote para `p.RemovePack(id)` (1.20.3+). Antes disso, ele fica até outro substituir.
- Versões diferentes pedem `pack_format` diferentes. Escolha a URL por `p.Protocol()`, ou use `supported_formats` no `pack.mcmeta`.
- `p.Address()` devolve o host que o cliente digitou, útil para montar a URL quando o arquivo está na mesma máquina.
- Servir o arquivo pelo próprio processo: um `http.Server` com `http.FileServer`, em outra porta, iniciado no `main`.

## Falhou o download?

1. Abra a URL num navegador de **fora** da sua rede. `localhost` só serve à sua máquina.
2. Confira o SHA-1: se o arquivo mudou e o hash não, o cliente recusa ou usa o pacote antigo.
3. O link precisa baixar direto o `.zip`, sem página intermediária.
4. O `pack.mcmeta` tem de estar na raiz do zip, não dentro de uma pasta.
5. Cliente 1.7 não recebe pacote.
