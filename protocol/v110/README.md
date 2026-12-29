# protocol/v110

Codec da Java Edition 1.9 – 1.9.4 (protocolo 107 a 110).

É a raiz da cadeia. Uma versão é um `Dialect`: um valor com os handlers dos pacotes, os formatos e as tabelas. `New` devolve um novo, então quem deriva muda só o que difere sem afetar o anterior. O comentário em `dialect.go` mostra como escrever o próximo elo.

Também cuida dos itens "disfarçados": os que o cliente antigo não tem aparecem como outro item, assinado para ser reconhecido na volta. As tabelas saem de `tools/gen112`.
