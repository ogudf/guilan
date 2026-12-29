# testbot

Um cliente Minecraft mínimo (1.17.1 por padrão) para testar servidores de ponta a ponta. Não compartilha código de pacotes com o servidor, então um erro no codec não se esconde dos dois lados.

```go
bot, err := testbot.Dial(h.Addr(), testbot.Options{Name: "ana"})
```

Ele anda, manda chat e comandos e acompanha chunks, blocos, jogadores visíveis e expulsões. Suba o servidor em `127.0.0.1:0` e veja o [guia de testes](../guides/Testes%20e%20Protocolo/1-testes.md).
