---
name: guilan-depurar
description: Diagnóstico de problemas comuns em servidores Guilan, do sintoma à causa. Use quando algo não funciona, como jogadores invisíveis, bater sem dano, bloco que volta, baú que não abre, hook que não dispara, servidor travado, panic ou data race.
---

# Depurar

Reproduza com um teste (`guilan-testes`), leia o log inteiro e só então mude código.

## Entrada

| Sintoma | Causa provável |
|---|---|
| ninguém conecta | porta ocupada, e o motor usou a próxima: veja `h.Addr()` no log |
| `Start` devolve erro | `Setup` falhou ou não criou nenhum mundo |
| cai no vazio | `Blocks.Spawn` fora do piso; os pés ficam um bloco acima dele |
| bot de teste preso ou expulso | antibot sem `Allow = antibot.DefaultAllow()` |
| segundo cliente recusado | `OnePerIP` |
| preso numa sala estranha | é a de login ou de verificação do antibot |
| hook roda antes do login | filtre com `guilan.InLogin(w)` e `InVerify(w)` |

## Jogadores e mundo

| Sintoma | Causa provável |
|---|---|
| jogadores **invisíveis** uns aos outros | falta `tablist.Attach` (ou `rooms`) |
| lista do tab duplicada ou piscando | `tablist` e `rooms` juntos, ou `PlayerInfo` enviado na mão |
| não quebra nem coloca | modo `Adventure` (o padrão), mundo editável pelo `/build` (**também o padrão**: `NoBuild: true` ou `Editable`), ou `Rules.Protected` |
| bloco volta depois de quebrado | a linha acima, um hook cancelou, ou o anticheat recusou o tempo |
| mapa carrega vazio | superplano 1.18+ (y -64) ou região errada |
| blocos viraram pedra | desconhecidos: veja `perdas.UnknownNames` |
| item largado com Q não cai | `e.Cancelled = false` em `Hooks.Item`, e `Config.Drops` |
| baú não abre | `Config.Containers` desligado |
| barra de fome parada, redstone morta, sem conquistas | desligadas por padrão |
| porta não abre no spawn | mundo editável pelo `/build` exige regra |

## Combate e movimento

| Sintoma | Causa provável |
|---|---|
| bater não fere | falta `combat.Attach`, `Active`/`CanHurt` recusam, ou modo criativo |
| dano em dobro | `combat` e um `Hooks.Attack` ou `OnAttack` seu aplicando dano |
| morre e fica na tela de morte | `Died` não cura nem reposiciona |
| puxado para trás | anticheat sem saber da velocidade: `Config.Movement` |
| mob parado | falta `Physics`; ou parede no caminho (não há busca de rota) |

## Código

| Sintoma | Causa provável |
|---|---|
| hook não dispara | outro devolveu `false` antes; no mesmo nível, o **último** registrado roda primeiro |
| handler roda duas vezes | `Attach` chamado duas vezes, ou hook registrado a cada partida |
| clique conta duas vezes | uma vez por mão: confira `e.Hand`, e `e.Repeat` em `Use` |
| panic "unknown block" ou "unknown item" | nome digitado passado a `State` ou `ItemID`: use `ParseSpec` e `LookupItem` |
| panic de ponteiro nil em comando | veio do console: `PlayerOnly: true` |
| `h.Drops` ou `h.Containers` nil | usados dentro do `Setup`, antes de existirem |
| mudança no item não aparece | `Get` devolve cópia: faça `Set` |
| data race | jogador ou entidade tocados fora do mundo deles: `p.Do` |

## Servidor travado

Um mundo que não responde costuma estar esperando canal, mutex ou banco. Mande `SIGQUIT` ao processo de desenvolvimento (Ctrl+\ no terminal): o Go imprime todas as goroutines **e encerra**. Procure a do mundo e veja em que linha parou.

```sh
go test -race -run TestQueFalha ./... -v
go vet ./...
```

Causas clássicas: `h.Stop` chamado de um hook; um mundo esperando resposta de outro; consulta ao banco num comando.

## Panic num tick

O motor recupera, registra e segue. O servidor "não cai", mas aquele callback parou no meio. Registre `Hooks.WorldPanic` e trate cada ocorrência como defeito.

```go
func vigiar(s *server.Server) {
	s.Hooks.WorldPanic.Add(server.Pass2(func(w *server.World, causa any) {
		s.Log().Error("panic", "mundo", w.Name(), "causa", causa)
	}))
}
```

## Parece defeito do motor?

Reduza a um `Setup` mínimo que falhe, anote a versão (`go list -m github.com/ogudf/guilan`) e a do cliente, procure no `CHANGELOG.md` do módulo e abra uma issue no repositório. Não edite o código no cache de módulos: para experimentar, clone o motor e use `replace` no `go.mod`.
