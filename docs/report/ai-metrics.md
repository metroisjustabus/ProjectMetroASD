# Análise do uso de IA no projeto

> **Para revisão (spec 007, T4).** Precisa da revisão de outro membro. Os números vêm de
> `ai-metrics-data.md` e `ai-log-gaps.md`, gerados por `bash docs/report/ai_metrics.sh` em
> 2026-12-09 sobre a `develop` mais o LOG-071 deste PR (62 registos). Os registos LOG-067 a LOG-070 e
> LOG-078 a LOG-081 (PRs #100 a #107) e LOG-063 a LOG-066 (PRs #96 a #99, do Rafael Gomes) ainda não
> entram nos números. **Passo final, depois de integrar os PRs:** voltar a correr o script e atualizar
> as tabelas, para incluir todos os registos (revisão do PR #108).
> Autonomia e tempo dos registos do João Canais a partir de LOG-059 são **estimativas do agente,
> marcadas como tal no registo** e a confirmar pelo membro (decisão do membro, 2026-12-09).

## 1. Qualidade do próprio registo (MX-01)

- **3 de 62 registos não são verificáveis.** LOG-003, LOG-004 e LOG-005 referem commits
  (`7f8a12b`, `3a91c4d`, `9b20e11`) que não existem no repositório. Têm o aspeto dos exemplos
  do modelo `docs/planning/Guia_Reg_IA.md` (LOG-004 fala de "modelos Prisma", que não fazem
  parte da stack). Até os autores confirmarem, ficam fora das métricas (D18).
- **35 registos têm campos por preencher** (autonomia, tempo humano ou ferramenta). São
  sobretudo registos retroativos (LOG-012 a LOG-019), registos do João Canais de LOG-020 a
  LOG-027 e LOG-043, e os registos do JLDuni (LOG-028 a LOG-052), que têm autonomia mas nunca o
  tempo humano. As médias abaixo usam só os registos com números.
- **O resto da evidência existe:** das 58 referências a commits e PRs, só as 3 acima falham
  (`ai-log-gaps.md`).

## 2. Números (MX-03)

Só registos verificados (58). A média de autonomia é ponderada pelo número de registos com valor.

| | Registos | Com autonomia | Autonomia média | Com tempo | Tempo humano |
|---|---:|---:|---:|---:|---:|
| Todos os verificados | 58 | 31 | 81 % | 22 | 850 min |
| JLDuni | 18 | 8 | 94 % | 0 | — |
| João Canais | 18 | 7 | 78 % | 7 | 195 min |
| Rafael Gomes | 11 | 10 | 75 % | 9 | 385 min |
| Sofia Saraiva | 7 | 5 | 73 % | 5 | 225 min |
| Rodrigo R. | 3 | 1 | 85 % | 1 | 45 min |

Por ferramenta (verificados): Claude Code (Opus 5.5) 22 registos, autonomia média 76 % (11 com
valor); ChatGPT Work / Codex 21, 75 % (10); Antigravity (Gemini) 8, 94 % (8). As outras
ferramentas têm um registo cada.

Leitura: a autonomia declarada é alta (81 %), mas o tempo humano só está registado em 22 dos 58
registos. Por isso, o total de 850 min é um **mínimo**, não o esforço humano real.

CI/CD (últimas 219 execuções no GitHub Actions, 2026-12-09):

| Workflow | Execuções | Taxa de sucesso |
|---|---:|---:|
| CI | 153 | 96 % |
| test-runner | 32 | 97 % |
| CD Pipeline | 32 | 72 % |
| `cd.yml` (nome antigo) | 2 | 0 % |

Desde 2026-12-03 o CI subiu de 90 % para 96 % e o CD de 58 % para 72 %.

A ligação de cada falha de CI a uma alteração feita por IA **não é automática**: os registos
não guardam o id da execução de CI em todos os casos. Fica como lacuna (ver §5).

## 3. Onde os agentes foram eficazes

- **Requisitos e planeamento:** LOG-001 identificou 26 ambiguidades no enunciado (2 rejeitadas
  pela equipa); LOG-009 preparou specs que passaram por aprovação humana fase a fase.
- **Qualidade e testes (LOG-010, LOG-011):** ESLint, `gofmt`, `go vet`, testes e smoke tests
  configurados, com uma falha deliberada para provar que o CI a apanha. O CI tem 96 % de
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
| LOG-022 | Coluna inventada `is_active` e um script em Python, linguagem fora da stack | Revisão da spec, antes do código |
| LOG-024 | Versões de dependências que exigiam Go 1.25 | Ver o registo |
| LOG-026 | Ocupação recalculada antes de gravar a validação | Testes |
| LOG-027 | Teste mal escrito que fazia falhar 2 testes | Diagnóstico humano demorado |
| LOG-059, LOG-060 | Erros de CSS vistos só nas capturas; scripts de verificação com erros próprios (expansão de chavetas, limite de registos por IP); a rota `/ticketing` em falta no Caddy | Capturas no Chrome e verificação manual |
| LOG-078 a LOG-081 (PRs abertos) | Publicador de eventos do Core nunca ligado; um `204` tratado como serviço indisponível; `Idempotency-Key` vazio enviado | O agente, ao verificar contra a stack real, com testes novos |

## 5. Práticas que evitaram ou detetaram problemas

- **`AGENTS.md` + SDD com aprovação humana por fase:** os erros de conteúdo (colunas, linguagem
  nova, decisões alteradas) foram apanhados antes de haver código.
- **Testes e falhas deliberadas:** provaram que os testes detetam o problema (LOG-010, LOG-011;
  nos PRs, LOG-024 e LOG-025). Em LOG-024 a falha deliberada prevista na spec **não** fez o
  teste falhar, o que mostrou que a proteção era dupla — uma descoberta útil, não um sucesso
  automático.
- **CI como porta:** lint, formatação, `vet` e testes correm em todos os PRs.
- **Revisão humana dos PRs:** apanhou os problemas de atribuição e de conteúdo.

**Lacunas do processo:** 35 registos sem autonomia, tempo ou ferramenta, 3 registos não verificáveis e falhas
de CI sem ligação ao registo. Recomendação: preencher os campos no mesmo PR da tarefa e
registar o id da execução de CI na evidência.

## 6. Apoio, decisão humana e validação

Os registos separam três papéis (campo "Prompt / Contexto", decisões nas specs e evidência):

| Papel | Quem | Onde se vê |
|---|---|---|
| **Apoio (geração)** | Agente: specs em rascunho, código, testes, documentação, capturas | Autonomia (%) e "Resultado / Erros" de cada registo |
| **Decisão** | Membro: aprovar cada fase SDD (`*:approved`), escolher entre opções (ex.: AM-08, "Via Core", "melhor esforço" para o broker), aceitar ou pedir alterações | Linha "Approved by …" em `tasks.md`; decisões citadas no registo e no PR |
| **Validação** | CI (lint, `vet`, testes), testes deliberadamente falhados, verificação manual no browser, revisão do PR por outro membro | Evidência: commits, PRs, execuções de CI, capturas em `specs/*/evidence/` |

A regra do `AGENTS.md` §7 (só um humano aprova) faz com que nenhum registo tenha decisão do
agente sem aprovação. Nos registos em que o agente decidiu algo sem perguntar (LOG-002), a
decisão foi revertida.

## 7. Prompts e privacidade

Esta análise e a tabela de resumo do `AI_LOGS.md` usam só o **resumo normalizado** do prompt
(campo "Prompt / Contexto": pedido, decisões e ficheiros de contexto). Os prompts completos ficam
apenas em `convo_log_files/` como evidência, sem credenciais. Nos registos do João Canais, a redação
dos prompts foi revista em 2026-12-10 (ortografia, clareza e tom): mantém o pedido e as decisões, mas
não é uma transcrição literal. As credenciais de teste e as
chaves ficam em variáveis de ambiente fora do repositório (`AGENTS.md` §6).

