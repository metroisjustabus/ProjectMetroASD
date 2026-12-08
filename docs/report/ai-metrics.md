# Análise do uso de IA no projeto

> **Rascunho para revisão (spec 007, T4).** Precisa da revisão de outro membro e de ser
> atualizado depois de: (1) os autores confirmarem LOG-003/004/005 e preencherem os campos
> "POR COMPLETAR" (T1); (2) entrarem na `develop` os registos LOG-020 a LOG-028, que hoje só
> existem nos PRs #49 a #54. Os números vêm de `ai-metrics-data.md` e `ai-log-gaps.md`, gerados
> por `bash docs/report/ai_metrics.sh` em 2026-12-03 sobre a `develop` (19 registos).

## 1. Qualidade do próprio registo (MX-01)

- **3 de 19 registos não são verificáveis.** LOG-003, LOG-004 e LOG-005 referem commits
  (`7f8a12b`, `3a91c4d`, `9b20e11`) que não existem no repositório. Têm o aspeto dos exemplos
  do modelo `docs/planning/Guia_Reg_IA.md` (LOG-004 fala de "modelos Prisma", que não fazem
  parte da stack). Até os autores confirmarem, ficam fora das métricas (D18).
- **8 registos têm campos por preencher** (LOG-012 a LOG-019): ferramenta, autonomia ou tempo
  humano. Foram criados retroativamente a partir do histórico git (LOG-018). As médias abaixo
  usam só os registos com números.
- **Toda a evidência restante existe:** 21 commits e 4 PRs referidos foram encontrados
  (`ai-log-gaps.md`).

## 2. Números (MX-03)

Só registos verificados (16):

| | Registos | Com autonomia | Autonomia média | Tempo humano |
|---|---:|---:|---:|---:|
| Todos os verificados | 16 | 8 | — | 280 min |
| João Canais | 6 | 4 | 74 % | 135 min |
| Rafael Gomes | 3 | 3 | 70 % | 100 min |
| Rodrigo R. | 3 | 1 | 85 % | 45 min |

CI/CD (últimas 97 execuções no GitHub Actions, 2026-12-03):

| Workflow | Execuções | Taxa de sucesso |
|---|---:|---:|
| CI | 51 | 90 % |
| test-runner | 25 | 96 % |
| CD Pipeline | 19 | 58 % |
| `cd.yml` (nome antigo) | 2 | 0 % |

A ligação de cada falha de CI a uma alteração feita por IA **não é automática**: os registos
não guardam o id da execução de CI em todos os casos. Fica como lacuna (ver §5).

## 3. Onde os agentes foram eficazes

- **Requisitos e planeamento:** LOG-001 identificou 26 ambiguidades no enunciado (2 rejeitadas
  pela equipa); LOG-009 preparou specs que passaram por aprovação humana fase a fase.
- **Qualidade e testes (LOG-010, LOG-011):** ESLint, `gofmt`, `go vet`, testes e smoke tests
  configurados, com uma falha deliberada para provar que o CI a apanha. O CI tem 90 % de
  sucesso.
- **Documentação de base:** `AGENTS.md` (LOG-006), normas de Git e template de PR (LOG-008),
  reorganização do repositório por componentes (LOG-019).

## 4. Onde falharam ou precisaram de intervenção

| Registo | O que aconteceu | Quem / o que apanhou |
|---|---|---|
| LOG-002 | O agente tentou alterar a decisão AM-08 sem perguntar | Revisão humana; revertido e transformado na regra "ambiguidade → parar e perguntar" do `AGENTS.md` §9 |
| LOG-006 | O `AGENTS.md` antigo descrevia outro projeto (TaskFlow Pro) | Revisão humana; reescrito |
| LOG-007 | Primeira versão do seed com paragens inventadas e UUIDs desnecessários | Revisão humana contra o mapa real; refeito |
| LOG-008 | Mensagem de commit mal formatada | Revisão antes do push |
| LOG-016 | ~20 commits de correção no CD (healthcheck, nome da imagem GHCR) | Execuções de CD falhadas (58 % de sucesso) |
| LOG-017 | Commit com atribuição automática do agente, contra a vontade do membro (PR #15; o registo ainda está por completar) | Membro; commit corrigido |

Registos ainda nos PRs (a confirmar quando entrarem na `develop`): LOG-022 (coluna inventada
`is_active` e um script em Python, linguagem fora da stack — ambos apanhados na revisão da
spec), LOG-024 (versões de dependências que exigiam Go 1.25), LOG-026 (ocupação recalculada
antes de gravar a validação — apanhado pelos testes), LOG-027 (teste mal escrito que fazia
falhar 2 testes — diagnóstico demorado).

## 5. Práticas que evitaram ou detetaram problemas

- **`AGENTS.md` + SDD com aprovação humana por fase:** os erros de conteúdo (colunas, linguagem
  nova, decisões alteradas) foram apanhados antes de haver código.
- **Testes e falhas deliberadas:** provaram que os testes detetam o problema (LOG-010, LOG-011;
  nos PRs, LOG-024 e LOG-025). Em LOG-024 a falha deliberada prevista na spec **não** fez o
  teste falhar, o que mostrou que a proteção era dupla — uma descoberta útil, não um sucesso
  automático.
- **CI como porta:** lint, formatação, `vet` e testes correm em todos os PRs.
- **Revisão humana dos PRs:** apanhou os problemas de atribuição e de conteúdo.

**Lacunas do processo:** 8 registos sem autonomia/tempo, 3 registos não verificáveis e falhas
de CI sem ligação ao registo. Recomendação: preencher os campos no mesmo PR da tarefa e
registar o id da execução de CI na evidência.
