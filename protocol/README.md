# protocol

A fronteira entre o jogo e os clientes. Aqui ficam os pacotes em forma independente de versão (`BlockChange`, `ChatMessage`...), texto, NBT, itens, vetores e a interface `Codec`.

O jogo só lida com esses tipos. Cada pasta `vNNN` traduz para uma faixa de versões, partindo da anterior e mudando apenas o que mudou:

| Pasta | Versões |
|---|---|
| [v110](v110/) | 1.9 – 1.9.4 |
| [v210](v210/) | 1.10 – 1.10.2 |
| [v316](v316/) | 1.11 – 1.11.2 |
| [v340](v340/) | 1.12 – 1.12.2 |
| [v404](v404/) | 1.13 – 1.13.2 |
| [v498](v498/) | 1.14 – 1.14.4 |
| [v578](v578/) | 1.15 – 1.15.2 |
| [v754](v754/) | 1.16 – 1.16.5 |
| [v755](v755/) | 1.17 – 1.17.1 |
| [v757](v757/) | 1.18 – 1.18.2 |
| [v759](v759/) | 1.19 – 1.19.4 |
| [v763](v763/) | 1.20 – 1.20.6 |
| [v767](v767/) | 1.21 – 1.21.11 |
| [v775](v775/) | 26.1 – 26.4.1 |

O número no nome é o do protocolo. A regra é um pacote por versão cheia. Para registrar todas, importe [all](all/); o `guilan` já faz isso.
