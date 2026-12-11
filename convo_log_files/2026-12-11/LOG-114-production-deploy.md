# LOG-114 — Estratégia de deployment e produção

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

> Redação revista; não é uma transcrição literal (ver LOG-083).

## Pedidos

1. Retirar a linha L6 do projeto.
2. Fazer a estratégia de deployment da issue #36 e concluir a tarefa.
3. O servidor de produção é de outro membro: dizer o que é preciso fazer nele.

## Decisões humanas

| Pergunta | Decisão |
|---|---|
| Rolling, Blue/Green ou Canary? | Blue/Green |
| Onde corre a produção? | No servidor de outro membro, que já tinha o runner `runner-ASD` e um endereço Tailscale Funnel |
| O que lança uma versão? | Push na `main`; o merge é feito por uma pessoa |
| A L6 só existe na base de dados da VM de development. Desativar ou apagar? | Apagar, como exceção à MI-07 |
| Acesso ao servidor | SSH com a chave de João Canais, instalada por ele |

## O que o agente fez

1. Confirmou que a L6 não está no código. Preparou um comando que a apaga com cópia de segurança e
   testou-o numa linha igual na stack local.
2. Escreveu a spec 036, o script de lançamento, os ficheiros Compose e o workflow de produção.
3. Ensaiou lançamentos, falhas e retrocessos na stack local.
4. Inspecionou o servidor por SSH antes de mudar alguma coisa.
5. Escreveu a estratégia para o relatório e o guia do servidor.
