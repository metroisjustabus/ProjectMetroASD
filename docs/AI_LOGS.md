# AI Logs — Registo Diário de Uso de IA

Evidências e métricas do uso de LLMs e agentes de IA ao longo do projeto
(template: `docs/planning/Guia_Reg_IA.md`, Parte 2). Os logs completos das sessões estão em
`convo_log_files/`.

## Campos

| Campo | Descrição |
|---|---|
| **ID Registo** | Identificador sequencial (`LOG-NNN`) |
| **Data** | Data da sessão (AAAA-MM-DD) |
| **Membro Equipa** | Quem conduziu/supervisionou o agente |
| **Fase SDLC** | Fase do ciclo de desenvolvimento |
| **Tarefa / Módulo** | Tarefa do plano ou módulo afetado |
| **Ferramenta IA** | Ferramenta e modelo usados |
| **Prompt / Contexto** | Prompt resumido e ficheiros de contexto fornecidos |
| **Autonomia (%)** | Percentagem do trabalho feito pelo agente |
| **Tempo Humano (min)** | Minutos de esforço humano (prompting, revisão, correção) |
| **Resultado / Erros** | Resultado obtido e erros detetados |
| **Evidência** | Commit SHA, PR, CI run ou ficheiro de log |

## Resumo

> **POR COMPLETAR** — registo criado retroativamente para commits que já existem mas não
> tinham entrada neste log. Os commits e ficheiros indicados são reais; os campos marcados
> `POR COMPLETAR` têm de ser preenchidos pelo membro que fez o trabalho. Se a tarefa não usou IA,
> preencher **Ferramenta IA** com `Nenhuma` e **Autonomia** com `0%`.

| ID | Data | Membro | Fase SDLC | Tarefa / Módulo | Ferramenta IA | Autonomia | Tempo Humano | Evidência |
|---|---|---|---|---|---|---:|---:|---|
| [LOG-001](#log-001) | 2026-10-10 | João Canais | Requisitos | Extração de ambiguidades do PDF | Gemini 3.5 Pro | 70% | 30 min | `04e7263` |
| [LOG-002](#log-002) | 2026-10-27 | Rodrigo R. | Requisitos | Revisão e validação com agente | Claude Code (Opus) | 85% | 45 min | `e3a3304` |
| [LOG-003](#log-003) | 2026-11-10 | João Dias | DevOps / CI | Pipeline de Build no GitHub Actions | Claude Code | 90% | 15 min | `7f8a12b` |
| [LOG-004](#log-004) | 2026-11-18 | Rafael Mota | Backend / Seed | Modelos Prisma de Paragens e Linhas | Cursor / Claude 3.5 | 80% | 20 min | `3a91c4d` |
| [LOG-005](#log-005) | 2026-11-24 | João Canais | Ticketing | Lógica de Validação com Idempotência | GitHub Copilot | 60% | 50 min | `9b20e11` |
| [LOG-006](#log-006) | 2026-11-13 | João Canais | Governance / IA | AGENTS.md com diretivas para agentes (Tarefa 9) | Claude Code (Opus 5.5) | 80% | 30 min | `ce85178` |
| [LOG-007](#log-007) | 2026-11-13 | João Canais | Backend / Seed | Seed Data: rede, horários, tarifário e ocupação (Tarefas 11-14) | Claude Code (Opus 5.5) | 60% | 60 min | `1d8e916` |
| [LOG-008](#log-008) | 2026-11-13 | João Canais | Processo / Git | Normas GitHub, GitFlow e template de PR | Claude Code (Opus 5.5) | 85% | 15 min | `d64c3d2` |
| [LOG-009](#log-009) | 2026-11-15 | Rafael Gomes | Governance / Planeamento | Preparação SDD das tarefas M2 de quality gates e testes | ChatGPT Work / Codex | 60% | 60 min | LOG-009 file |
| [LOG-010](#log-010) | 2026-11-15 | Rafael Gomes | DevOps / CI | Implementação dos quality gates da Task 3 / spec 001 | ChatGPT Work / Codex | 75% | 15 min | `b2c63b5`, PR #4 |
| [LOG-011](#log-011) | 2026-11-15 | Rafael Gomes | Testing / CI | Implementação dos testes iniciais da Task 4 / spec 002 | ChatGPT Work / Codex | 75% | 25 min | `5a20084`, PR #8 |
| [LOG-012](#log-012) | 2026-10-06 a 2026-10-13 | JLDuni / Rodrigo R. (por confirmar) | Setup / Estrutura | Estrutura inicial do repositório e sugestão de tech stack | POR COMPLETAR | POR COMPLETAR | POR COMPLETAR | `9aaeb4b`, `388ffaa`, `8223204`, `7656a97` |
| [LOG-013](#log-013) | 2026-10-27 | João Canais | Requisitos | Secção de participação da IA e decomposição do sistema em requirements.md | POR COMPLETAR | POR COMPLETAR | POR COMPLETAR | `242cf62` |
| [LOG-014](#log-014) | 2026-11-03 a 2026-11-10 | Rodrigo R. | DevOps / CI | Port de Python para Go/Gin + React/Vite, Dockerfile e CI Docker | POR COMPLETAR | POR COMPLETAR | POR COMPLETAR | `6fd5db1`, `a5bb38d`, `ce56adf`, `abc6b3f`; LOG-014 files |
| [LOG-015](#log-015) | 2026-11-10 | Rodrigo R. | Processo / Git | CODEOWNERS e conversão do plano Excel para Markdown | POR COMPLETAR | POR COMPLETAR | POR COMPLETAR | `f2e303f`, `f20691f` |
| [LOG-016](#log-016) | 2026-11-14 a 2026-11-16 | JLD43 (por confirmar) | DevOps / CD | Pipeline CD: build/push GHCR e deploy para dev | POR COMPLETAR | POR COMPLETAR | POR COMPLETAR | `8156f3d` … `710f902`, PR #9 |
| [LOG-017](#log-017) | 2026-11-17 | João Canais | Governance / IA | Regra AGENTS.md: seguir GITHUB_GUIDELINES e registar em AI_LOGS | POR COMPLETAR | POR COMPLETAR | POR COMPLETAR | `b738c52`, PR #15 |
| [LOG-018](#log-018) | 2026-11-24 | Sofia Saraiva | Documentação / Processo | Análise do estado do repo, registo retroativo de commits sem log e reorganização da documentação | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | commit pendente |
| [LOG-019](#log-019) | 2026-11-25 | Sofia Saraiva | Arquitetura / Estrutura | Reorganização do repositório por componentes (`services/`, `web/`, `contracts/`) e `docs/architecture.md` | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | commit pendente |
| [LOG-020](#log-020) | 2026-11-30 | João Canais | Processo / Git / CI-CD | Integração dos ramos na `main`, sincronização da `develop` e fluxo GitFlow nos workflows | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | PR #43, #44, #45; LOG-020 file |
| [LOG-021](#log-021) | 2026-11-30 | João Canais | Planeamento | Divisão das tarefas 7–34 pelos 5 membros (issues + plano) | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | PR #46; LOG-021 file |
| [LOG-022](#log-022) | 2026-12-03 | João Canais | Planeamento / SDD | Specs 003–007 (até `tasks:approved`) das tarefas 17, 22, 23, 24 e 32 | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | `9554681`…`e81d08a`; cada spec no ramo da sua tarefa |
| [LOG-023](#log-023) | 2026-12-03 | João Canais | Design / WebApp | Guia de design visual comum da web app (spec 008, `plan:draft`) e pré-visualização em `design/` (raiz) | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | Issue #48; `5ec14af`, PR #49 |
| [LOG-024](#log-024) | 2026-12-03 | João Canais | Implementação / Backend | Tarefa 22: compra idempotente, carteira e expiração de bilhetes (spec 003) | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | `161bc13`, PR #50, `118d16b` |
| [LOG-025](#log-025) | 2026-12-03 | João Canais | Implementação / Backend | Tarefa 23: API de validação idempotente (spec 004) | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | `3aa4f78`, PR #51, `5c36b3f` |
| [LOG-026](#log-026) | 2026-12-03 | João Canais | Implementação / Backend | Tarefa 24: ocupação dinâmica das viagens (spec 005) | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | `fa4ff9c`, PR #52, `d2bd0da` |
| [LOG-027](#log-027) | 2026-12-03 | João Canais | Implementação / Frontend | Tarefa 17: loja e carteira de bilhetes na web app (spec 006) | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | `ff5d905`, PR #53, `3e505a1` |
| [LOG-028](#log-028) | 2026-12-03 | JLDuni | Governance / SDD | T1 da spec 003 (`003-m3-live-tracking-ui`): inicializar `prompt-log.md` e alinhar `.status` | Antigravity (Gemini) | 90% | POR COMPLETAR | `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente |
| [LOG-029](#log-029) | 2026-12-03 | JLDuni | Ticketing / Domain | T2 da spec 003 (`FR16`, `AM-07`): calculadora configurável de capacidade e testes unitários | Antigravity (Gemini) | 95% | POR COMPLETAR | `services/ticketing/internal/domain/occupancy.go`; commit pendente |
| [LOG-030](#log-030) | 2026-12-03 | JLDuni | Ticketing / API | T3 da spec 003 (`FR16`, `IN-02`, `NFR7`): endpoint público `GET /api/occupancy/{tripInstanceId}`, store em memória, `/health` e testes HTTP | Antigravity (Gemini) | 95% | POR COMPLETAR | `services/ticketing/internal/api/occupancy.go`; commit pendente |
| [LOG-031](#log-031) | 2026-12-05 | JLDuni | Core / Domain | T4 da spec 003 (`FR5`, `FR6`–`FR8`, `AM-09`–`AM-11`, `MI-04`, `MI-09`): projeção de disrupções em instâncias de viagem e testes dos 4 estados | Antigravity (Gemini) | 95% | POR COMPLETAR | `services/core/internal/domain/trip_projection.go`; commit pendente |
| [LOG-032](#log-032) | 2026-12-05 | JLDuni | Core / API | T5 da spec 003 (`FR5`, `IN-02`, `NFR7`): endpoint público `GET /api/trips/{tripInstanceId}`, store em memória e testes de contrato | Antigravity (Gemini) | 95% | POR COMPLETAR | `services/core/internal/api/trips.go`; commit pendente |
| [LOG-033](#log-033) | 2026-12-05 | JLDuni | Frontend / UI | T6 da spec 003 (`FR5`, `FR16`, `AM-08`, `MI-09`, `NFR1`, `NFR2`): `TripTrackingPage`, `CapacityBadge`, polling de 5s, formatação `Europe/Lisbon`, degradação graciosa e testes Vitest | Antigravity (Gemini) | 95% | POR COMPLETAR | `web/src/pages/passenger/TripTrackingPage.jsx`; commit pendente |
| [LOG-034](#log-034) | 2026-12-05 | JLDuni | Verificação / Governance | T7 da spec 003 (`FR5`, `FR16`, `NFR8`): verificação final dos testes/linters (`core`, `ticketing`, `web`), confirmação de `prompt-log.md` (T1–T7) e transição de `.status` para `implementation:done` | Antigravity (Gemini) | 95% | POR COMPLETAR | `.ai/sdd/specs/003-m3-live-tracking-ui/.status`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente |
| [LOG-035](#log-035) | 2026-12-07 | JLDuni | Frontend / Design System | T8 da spec 003 (`FR5`, `FR16`, `AGENTS.md §9.6`): alinhamento visual de `TripTrackingPage`, `CapacityBadge` e `App` com `design/README.md` e `design/index.html` (`Parkinsans`, `#FAC85A`, `#191428`) | Antigravity (Gemini) | 95% | POR COMPLETAR | `web/src/App.css`; `web/src/pages/passenger/TripTrackingPage.jsx`; `web/src/components/CapacityBadge.jsx`; commit pendente |

| [LOG-036](#log-036) | 2026-12-08 | JLDuni | Revisão / Integração | PR #63 — arranque Core e contratos FR5/FR16 | ChatGPT Work / Codex | POR COMPLETAR | POR COMPLETAR | [Evidência](../.ai/sdd/specs/003-m3-live-tracking-ui/implementation_summary_003_m3_live_tracking_ui.md#pr-63-review-verification) |

---

## Registos detalhados

### LOG-001

- **Data:** 2026-10-10
- **Membro:** João Canais
- **Fase SDLC:** Requisitos
- **Tarefa / Módulo:** Extração de ambiguidades do PDF
- **Ferramenta IA:** Gemini 3.5 Pro
- **Prompt / Contexto:** Prompt: 'Analisa o enunciado e lista ambiguidades AM-XX'
- **Autonomia:** 70%
- **Tempo humano:** 30 min
- **Resultado / Erros:** Identificou 26 itens. 2 foram rejeitados por decisão da equipa.
- **Evidência:** commit `04e7263`

### LOG-002

- **Data:** 2026-10-27
- **Membro:** Rodrigo R.
- **Fase SDLC:** Requisitos
- **Tarefa / Módulo:** Revisão e validação com agente
- **Ferramenta IA:** Claude Code (Opus)
- **Prompt / Contexto:** Leitura do repositório para procurar lacunas de requisitos
- **Autonomia:** 85%
- **Tempo humano:** 45 min
- **Resultado / Erros:** Detetou falta de requisitos de CI/CD. Tentou alterar AM-08 (revertido).
- **Evidência:** commit `e3a3304`

### LOG-003

- **Data:** 2026-11-10
- **Membro:** João Dias
- **Fase SDLC:** DevOps / CI
- **Tarefa / Módulo:** Pipeline de Build no GitHub Actions
- **Ferramenta IA:** Claude Code
- **Prompt / Contexto:** Prompt: 'Cria workflow .github/workflows/ci.yml com build e linter'
- **Autonomia:** 90%
- **Tempo humano:** 15 min
- **Resultado / Erros:** Pipeline criada e funcional à 1.ª tentativa. Passou em 100% dos linters.
- **Evidência:** commit `7f8a12b`

### LOG-004

- **Data:** 2026-11-18
- **Membro:** Rafael Mota
- **Fase SDLC:** Backend / Seed
- **Tarefa / Módulo:** Modelos Prisma de Paragens e Linhas
- **Ferramenta IA:** Cursor / Claude 3.5
- **Prompt / Contexto:** Contexto: Schema das tabelas 'stops' e 'lines' do Excel v4
- **Autonomia:** 80%
- **Tempo humano:** 20 min
- **Resultado / Erros:** Gerou os modelos e migrations SQL. Corrigido tipo de dados de lat/long.
- **Evidência:** commit `3a91c4d`

### LOG-005

- **Data:** 2026-11-24
- **Membro:** João Canais
- **Fase SDLC:** Ticketing
- **Tarefa / Módulo:** Lógica de Validação com Idempotência
- **Ferramenta IA:** GitHub Copilot
- **Prompt / Contexto:** Implementar chave de idempotência no endpoint /tickets/validate
- **Autonomia:** 60%
- **Tempo humano:** 50 min
- **Resultado / Erros:** IA gerou validação simples. Esforço humano para garantir NFR3 (cache/redis).
- **Evidência:** commit `9b20e11`

### LOG-006

- **Data:** 2026-11-13
- **Membro:** João Canais
- **Fase SDLC:** Governance / IA
- **Tarefa / Módulo:** AGENTS.md com diretivas para agentes (Tarefa 9)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: requirements.md, Dados_Seed, Diretivas GitHub. Prompt: 'Cria AGENTS.md com regras de arquitetura, idempotência (NFR3) e schemas BD'
- **Autonomia:** 80%
- **Tempo humano:** 30 min
- **Resultado / Erros:** AGENTS.md antigo descrevia outro projeto (TaskFlow Pro); reescrito. Regra de IDs ajustada após revisão humana.
- **Evidência:** commit `ce85178`

### LOG-007

- **Data:** 2026-11-13
- **Membro:** João Canais
- **Fase SDLC:** Backend / Seed
- **Tarefa / Módulo:** Seed Data: rede, horários, tarifário e ocupação (Tarefas 11-14)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: Dados_Seed, mapa Rede Metrobus, requirements.md (AM-01..07). Prompt: 'Define os dados seed só com tabelas'
- **Autonomia:** 60%
- **Tempo humano:** 60 min
- **Resultado / Erros:** 1.ª versão tinha paragens inventadas e UUIDs desnecessários; refeita com o mapa Metrobus. Coordenadas GPS não obtidas (OSM indisponível). Utilizadores seed removidos. Detetou 4 inconsistências no Dados_Seed.
- **Evidência:** commit `1d8e916`

### LOG-008

- **Data:** 2026-11-13
- **Membro:** João Canais
- **Fase SDLC:** Processo / Git
- **Tarefa / Módulo:** Normas GitHub, GitFlow e template de PR
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: Diretivas_GIT_HUB_FLOW, Guia_Reg_IA. Prompt: 'Cria GITHUB_GUIDELINES.md com as normas do Excel'
- **Autonomia:** 85%
- **Tempo humano:** 15 min
- **Resultado / Erros:** Criados GITHUB_GUIDELINES.md e pull_request_template.md. 1.º commit ficou com mensagem mal formatada; corrigido antes do push.
- **Evidência:** commit `d64c3d2`

### LOG-009

- **Data:** 2026-11-15
- **Membro:** Rafael Gomes
- **Fase SDLC:** Governance / Planeamento
- **Tarefa / Módulo:** Preparação SDD das tarefas M2 de quality gates e testes
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Contexto: enunciado, Google Sheet, AGENTS.md, requirements.md, workflow CI e estado do repositório. Resumo: identificar responsabilidades e preparar o fluxo SDD, Git e registo de IA para as tarefas 3 e 4.
- **Autonomia:** 60%
- **Tempo humano:** 60 min
- **Resultado / Erros:** Tarefas 3 e 4 identificadas; plano e duas specs preparados. Triggers, requisitos, designs e tasks aprovados com revisão humana. Sonar foi adiado. Implementação pausada até indicação da branch e autorização explícita.
- **Evidência:** `convo_log_files/2026-11-15/LOG-009-governance-planning.md`; commit pendente

### LOG-010

- **Data:** 2026-11-15
- **Membro:** Rafael Gomes
- **Fase SDLC:** DevOps / CI
- **Tarefa / Módulo:** Implementação dos quality gates da Task 3 / spec 001
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Contexto: spec 001 aprovada, workflow CI, backend Go e frontend React/Vite. Resumo: implementar e validar gates obrigatórios de formatação, análise estática e lint sem commit nem push.
- **Autonomia:** 75%
- **Tempo humano:** 15 min
- **Resultado / Erros:** ESLint, lockfile e job quality configurados; triggers atualizados; lint, build, gofmt e go vet passaram. Falha deliberada de lint foi detetada e revertida. CI do PR #4 passou nos jobs quality e build-and-verify.
- **Evidência:** Issue #2; commit `b2c63b5`; PR #4; CI run `43753488922`; `convo_log_files/2026-11-15/LOG-010-code-quality-implementation.md`

### LOG-011

- **Data:** 2026-11-15
- **Membro:** Rafael Gomes
- **Fase SDLC:** Testing / CI
- **Tarefa / Módulo:** Implementação dos testes iniciais da Task 4 / spec 002
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Contexto: spec 002 aprovada, endpoints Go/Gin e workflow CI. Resumo: criar testes unitários para os endpoints atuais, adicionar um job de testes bloqueante e preservar os smoke tests sem guardar prompts textuais.
- **Autonomia:** 75%
- **Tempo humano:** 25 min
- **Resultado / Erros:** Testes de /health e /api/hello adicionados; falha deliberada detetada e revertida; gofmt, go vet, go test, build Docker e smoke tests passaram. CI do PR #8 passou nos jobs quality, tests e build-and-verify.
- **Evidência:** Issue #5; commit `5a20084`; PR #8; CI run `43903698598`; `convo_log_files/2026-11-15/LOG-011-initial-tests-implementation.md`

### LOG-012

> **POR COMPLETAR** — registo retroativo; preencher os campos marcados.

- **Data:** 2026-10-06 a 2026-10-13
- **Membro:** POR COMPLETAR (autores git: `JLDuni`, `JLD43`, `Rodrigo R`)
- **Fase SDLC:** Setup / Estrutura
- **Tarefa / Módulo:** Estrutura inicial do repositório (`src/`, `.ai/sdd`, `.ai/steering`, `.gitignore`) e sugestão de tech stack (`docs/teckStack.md`)
- **Ferramenta IA:** POR COMPLETAR
- **Prompt / Contexto:** POR COMPLETAR
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** POR COMPLETAR
- **Evidência:** commits `9aaeb4b`, `388ffaa`, `8223204`, `7656a97`

### LOG-013

> **POR COMPLETAR** — registo retroativo; preencher os campos marcados.

- **Data:** 2026-10-27
- **Membro:** João Canais
- **Fase SDLC:** Requisitos
- **Tarefa / Módulo:** `docs/requirements.md` — secção 6 (decomposição do sistema) e secção 7 (evidência de uso de IA)
- **Ferramenta IA:** POR COMPLETAR
- **Prompt / Contexto:** POR COMPLETAR
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** POR COMPLETAR
- **Evidência:** commit `242cf62`

### LOG-014

> **POR COMPLETAR** — registo retroativo; preencher os campos marcados.

- **Data:** 2026-11-03 a 2026-11-10
- **Membro:** Rodrigo R.
- **Fase SDLC:** DevOps / CI
- **Tarefa / Módulo:** Port do esqueleto da aplicação de Python/Flask para Go/Gin (backend) e React/Vite (frontend); Dockerfile multi-stage; workflow `ci-docker.yml`
- **Ferramenta IA:** POR COMPLETAR (as conversas guardadas indicam um assistente de chat; confirmar qual)
- **Prompt / Contexto:** POR COMPLETAR (conversa completa em `convo_log_files/2026-11-03/`)
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** POR COMPLETAR
- **Evidência:** commits `6fd5db1`, `30d1d64`, `a5bb38d`, `ce56adf`, `9f1a0c2`, `abc6b3f`; `convo_log_files/2026-11-03/LOG-014-port-to-go.md`; `convo_log_files/2026-11-03/LOG-014-port-to-go-p2.md`

### LOG-015

> **POR COMPLETAR** — registo retroativo; preencher os campos marcados.

- **Data:** 2026-11-10
- **Membro:** Rodrigo R.
- **Fase SDLC:** Processo / Git
- **Tarefa / Módulo:** Ficheiro CODEOWNERS e conversão do plano Excel para Markdown (`docs/excels/*`)
- **Ferramenta IA:** POR COMPLETAR
- **Prompt / Contexto:** POR COMPLETAR
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** POR COMPLETAR
- **Evidência:** commits `f2e303f`, `f20691f`, `d58a82e`, `3ab4e50`

### LOG-016

> **POR COMPLETAR** — registo retroativo; preencher os campos marcados.

- **Data:** 2026-11-14 a 2026-11-16
- **Membro:** POR COMPLETAR (autor git: `JLD43`)
- **Fase SDLC:** DevOps / CD
- **Tarefa / Módulo:** Pipeline CD (`cd.yml`): build e push da imagem para GHCR e deploy para o ambiente de desenvolvimento no self-hosted runner (`deploy/docker-compose.dev.yml`) (Tarefas 5–7)
- **Ferramenta IA:** POR COMPLETAR
- **Prompt / Contexto:** POR COMPLETAR
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** POR COMPLETAR (o histórico mostra ~20 commits de correção — `fix`, `testing CD`, healthcheck removido e reposto, nome da imagem GHCR alterado — descrever as falhas e o retrabalho)
- **Evidência:** commits `8156f3d` a `710f902`; PR #9

### LOG-017

> **POR COMPLETAR** — registo retroativo; preencher os campos marcados.

- **Data:** 2026-11-17
- **Membro:** João Canais
- **Fase SDLC:** Governance / IA
- **Tarefa / Módulo:** AGENTS.md — tornar obrigatório seguir `GITHUB_GUIDELINES.md` e registar cada tarefa em `AI_LOGS.md`; criação de `docs/AI_LOGS.md`
- **Ferramenta IA:** POR COMPLETAR
- **Prompt / Contexto:** POR COMPLETAR
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** POR COMPLETAR
- **Evidência:** commit `b738c52`; PR #15

### LOG-018

- **Data:** 2026-11-24 a 2026-11-25
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Documentação / Processo
- **Tarefa / Módulo:** Análise do estado do repositório face ao enunciado; registo  dos commits sem entrada no AI_LOGS; reorganização de `convo_log_files/`; limpeza e estruturação da documentação (branch `feature/M3-structuring-docs`)
- **Ferramenta IA:** Claude
- **Prompt / Contexto:** Contexto: enunciado do projeto (PDF), AGENTS.md, histórico git, `docs/`, `convo_log_files/`. Resumo: avaliar onde está o projeto; marcar como "por completar" os commits feitos sem log; mover as conversas de `convo_log_files/3/11/` para a convenção `AAAA-MM-DD/LOG-NNN-*.md`; não alterar LOG-003 e LOG-005 (exemplos). Depois: renomear `docs/excels/` para `docs/planning/` com extensão `.md`, mover o CODEOWNERS, apagar duplicados, preencher os ficheiros vazios e atualizar os estados do plano, confirmando cada passo com a humana antes de mover ficheiros.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Criadas entradas LOG-012 a LOG-017 (por completar) a partir do histórico git; conversas do port para Go movidas para `convo_log_files/2026-11-03/` e associadas a LOG-014. `docs/excels/` → `docs/planning/*.md` (referências atualizadas em AGENTS.md, GITHUB_GUIDELINES.md e AI_LOGS.md; registos históricos não alterados). CODEOWNERS movido para `.github/` (antes estava em `.github/workflows/`, onde o GitHub o ignora) e caminhos `/src/`, `/tests/` corrigidos para `/backend/`, `/frontend/`. Apagados `docs/teckStack.md` (duplicado), `.github/workflows/requirements.txt` e o bloco Python comentado do Dockerfile. Preenchidos `.ai/steering/*`, `docs/deliveries.md` e o template `000-feature-example` só com conteúdo já existente nos documentos do projeto. Estados de `Plano_Tarefas.md` e `Resumo_Projeto.md` atualizados com evidência.
- **Evidência:** commit pendente

### LOG-019

- **Data:** 2026-11-25
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Arquitetura / Estrutura
- **Tarefa / Módulo:** Reorganizar o repositório por componentes em vez de uma pasta `backend/` única e documentar a estrutura
- **Ferramenta IA:** Claude
- **Prompt / Contexto:**  Resumo: planeamento da estrutura do repo e agente pedido para reorganizar o repositório, com cada ficheiro novo contendo apenas um comentário com o seu propósito, e para documentar a estrutura.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** `backend/` → `services/core/` (módulo Go renomeado) e `frontend/` → `web/`; criados placeholders para `services/ticketing/`, `services/notification/`, `contracts/` (OpenAPI e JSON Schema dos 6 eventos), `deploy/docker-compose.prod.yml` e `deploy/.env.example`; CI, Dockerfile da raiz, `.gitignore`, `.dockerignore` e CODEOWNERS atualizados; criado `docs/architecture.md` com 7 questões em aberto para a equipa (incluindo duas tabelas que não existem no modelo de dados). A imagem continua a ser única (Dockerfile da raiz); a separação das imagens fica para depois. Validação local (2026-11-25, em contentores Docker iguais ao CI): `npm run lint` e `npm run build` passaram; `gofmt` sem problemas nos 17 ficheiros Go dos 3 serviços; `go vet`, `go test` e `go build` de `services/core` passaram; imagem da raiz construída e smoke test OK (`/health`, `/api/hello` e `/` responderam).
- **Evidência:** commit pendente

### LOG-020

- **Data:** 2026-11-30
- **Membro:** João Canais
- **Fase SDLC:** Processo / Git / CI-CD
- **Tarefa / Módulo:** Integrar na `main` todos os ramos de tarefas, sincronizar a `develop` com a `main` e ajustar os workflows ao GitFlow (push primeiro para `develop`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 5 prompts, em texto integral em `convo_log_files/2026-11-30/LOG-020-merge-branches-gitflow.md`. Contexto: repositório, `AGENTS.md`, `docs/GITHUB_GUIDELINES.md`, histórico de PRs e CI.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Só o commit `219e0be` (reorganização por componentes) faltava na `main` → PR #43, sem conflitos, CI verde. `develop` sincronizada pelo PR #44 (7 conflitos resolvidos com a versão da `main`, após confirmar que nada se perdia) e workflows ajustados pelo PR #45 (CD para dev a partir da `develop`, CI em PRs para `main`, `test-runner` manual). O agente tentou fazer merge do próprio PR #44 e foi bloqueado pelo classificador de permissões (sem revisão humana); o merge foi feito pelo membro. Ficou por corrigir `deploy/docker-compose.local.yml` (caminhos antigos).
- **Evidência:** PR #43 (`866c306`), PR #44 (`28b99b8`), PR #45 (`b589f71`); CI run `46440553179`; `convo_log_files/2026-11-30/LOG-020-merge-branches-gitflow.md`

### LOG-021

- **Data:** 2026-11-30
- **Membro:** João Canais
- **Fase SDLC:** Planeamento
- **Tarefa / Módulo:** Divisão das tarefas 7–34 e da entrega final pelos 5 membros
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 3 prompts, em texto integral em `convo_log_files/2026-11-30/LOG-021-task-division.md`. Contexto: issues abertas, `docs/planning/Plano_Tarefas.md`.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Issues #16–#39 atribuídas por componente e coluna "Responsável" do plano preenchida; reequilíbrio pedido pelo membro (#25 → João Dias, #35 → Rodrigo). Sem acesso aos campos do GitHub Project (falta o scope `project` no token). Assumido `JLDuni` = João Dias (por confirmar).
- **Evidência:** PR #46; `convo_log_files/2026-11-30/LOG-021-task-division.md`

### LOG-022

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Planeamento / SDD
- **Tarefa / Módulo:** Tarefas 18, 23, 24, 25 e 33 (issues #27, #23, #29, #33, #38): specs 003–007
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 1 prompt, em texto integral em `convo_log_files/2026-12-03/LOG-022-ticketing-specs-planning.md`. Contexto: `AGENTS.md`, `docs/requirements.md`, `docs/planning/Dados_Seed.md`, `docs/seed/`, `docs/architecture.md`, `.ai/steering/`, template de spec.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** 5 specs criadas com `idea.md` e `plan.md`; o membro aprovou as 19 recomendações (`plan:approved`) e o agente escreveu `requirements.md` (`requirements:draft`). O agente apanhou na própria revisão uma coluna inventada (`is_active` em `ticket_types`) e removeu-a. Inicialmente 19 decisões em aberto (D1–D19) listadas com recomendação para aprovação humana, sem código de produção (`AGENTS.md` §7). Detetadas inconsistências na documentação (`price` vs `price_cents`, `code` em `ticket_types`, idempotência da compra, posse de `trip_occupancy`, formato do JWT) e dependências de tarefas de outros membros (10, 15, 20, 26).
- **Evidência:** commits `9554681` a `e81d08a` (ramo `feature/M3-ticketing-specs`, integrado no ramo da tarefa 22 por `da56d88` e depois apagado a pedido do membro); cada spec ficou no ramo da sua tarefa; `convo_log_files/2026-12-03/LOG-022-ticketing-specs-planning.md`

### LOG-023

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Design / WebApp
- **Tarefa / Módulo:** Guia de design visual comum da web app, a cumprir por todos os membros que fazem páginas (issue #48)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 11 prompts e 1 resposta, em texto integral em `convo_log_files/2026-12-03/LOG-023-webapp-design-system.md`. Contexto: `web/src/`, `docs/seed/01-rede-paragens-linhas.md` e `03-tarifario.md`, CSS de gocoimbra.pt (referência visual pedida pelo membro).
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Spec 008 em `plan:draft` com decisões D20–D24 (D21 e D23 atualizadas: amarelo `#FAC85A`, navy `#191428`, Parkinsans) e pré-visualização em `design/index.html` (pasta na raiz, movida de `docs/design/` a pedido do membro) (também em https://claude.ai/artifact/4otfJh6zqSH3mjqLb2aSZs). Quatro iterações; as duas primeiras rejeitadas pelo membro por parecerem genéricas. O logótipo oficial do Metrobus não foi reproduzido (marca de terceiros). A verificação de contraste mostrou que L3 e L4 não podem ter texto branco (2,58:1 e 3,36:1); passam a texto escuro.
- **Evidência:** Issue #48; commits `5ec14af`, `62f97d9` e seguinte; PR #49; `convo_log_files/2026-12-03/LOG-023-webapp-design-system.md`
- **Integração na develop e regra no AGENTS.md (2026-12-07):** a pedido do membro, os 3 commits do design foram aplicados num ramo novo (o ramo do PR #49 vinha de uma `develop` antiga e tinha conflitos), integrado na `develop` pelo PR #64 e o `AGENTS.md` passou a obrigar todas as tarefas de frontend a seguir `design/` (fontes de verdade e regra 9.6). Evidência: commit `d6c9248`; `convo_log_files/2026-12-07/LOG-023-design-main-agents.md`.

### LOG-024

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Backend
- **Tarefa / Módulo:** Tarefa 22 — compra e expiração de bilhetes (issue #23, spec 003)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 1 prompt e 3 respostas, em texto integral em `convo_log_files/2026-12-03/LOG-024-ticketing-purchase-impl.md`. Contexto: spec 003 aprovada, `AGENTS.md`, `docs/seed/03-tarifario.md`, `services/core`.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Serviço Ticketing com compra idempotente (UNIQUE na mesma transação, 200 replay, 409), carteira, expiração, JWT e `/health`; `go test -race` verde (inclui 20 pedidos concorrentes → 1 bilhete). A falha deliberada mostrou que tirar só a restrição UNIQUE não faz o teste falhar (escritas já serializadas); tirar a pesquisa e a restrição faz. `go mod tidy` escolheu versões que exigem Go 1.25; fixadas versões compatíveis com Go 1.23.
- **Evidência:** commit `161bc13`; PR #50; `convo_log_files/2026-12-03/LOG-024-ticketing-purchase-impl.md`
- **Revisão do PR #50 (2026-12-05):** Comentário do Rafasta236 lido e corrigido: o teste do tipo desconhecido verifica também que `passenger_tickets` fica vazio. `go test -race` verde. Evidência: commit `118d16b`; `convo_log_files/2026-12-05/LOG-024-review-fixes.md`.

### LOG-025

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Backend
- **Tarefa / Módulo:** Tarefa 23 — API de validação idempotente (issue #29, spec 004)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 2 prompts e 3 respostas, em texto integral em `convo_log_files/2026-12-03/LOG-025-ticketing-validation-impl.md`. Contexto: spec 004 aprovada, código da tarefa 22, `AGENTS.md` §3–§4.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Validação idempotente numa só transação (UNIQUE na chave, DUPLICATE na mesma viagem, REJECTED com motivo) e cliente do Core com timeout, 3 tentativas, backoff e cache. `go test -race` verde (20 pedidos concorrentes → 1 linha e 1 desconto; corrida pela última viagem → 1 aceite). Falha deliberada (desconto fora da transação) fez o teste da corrida falhar em 10 de 10 execuções. Primeira versão da falha deliberada não compilava; refeita. Limitação: numa repetição, `reason` e `remaining_journeys` são recalculados (não guardados, D9).
- **Evidência:** commit `3aa4f78`; PR #51; `convo_log_files/2026-12-03/LOG-025-ticketing-validation-impl.md`
- **Revisão do PR #51 (2026-12-05):** 3 comentários do Rafasta236 corrigidos: chave verificada antes do Core (repetição 200 mesmo com Core 404/em baixo; outra viagem 409); `remaining_journeys_after` guardado para a repetição devolver a resposta original; validade verificada na hora da decisão (D25, proposta a aprovar). 4 testes novos; os da chave e da hora falham com o código anterior. Fica resolvida a limitação de `remaining_journeys` referida acima. Evidência: commit `5c36b3f`; `convo_log_files/2026-12-05/LOG-025-review-fixes.md`.

### LOG-026

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Backend
- **Tarefa / Módulo:** Tarefa 24 — calcular ocupação dinamicamente (issue #33, spec 005)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 2 prompts e 3 respostas, em texto integral em `convo_log_files/2026-12-03/LOG-026-ticketing-occupancy-impl.md`. Contexto: spec 005 aprovada, código das tarefas 22 e 23.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Ocupação recalculada das validações ACCEPTED dentro da transação da validação, estados LOW/MEDIUM/FULL configuráveis, leitura pública e ajuste STAFF. `go test -race` verde. Erro do agente apanhado pelos testes: recálculo antes de gravar a validação (a nova não contava); corrigido.
- **Evidência:** commit `fa4ff9c`; PR #52; `convo_log_files/2026-12-03/LOG-026-ticketing-occupancy-impl.md`
- **Revisão do PR #52 (2026-12-05):** Comentário do Rafasta236 corrigido: `trip_full` passa a ser guardado em `ticket_validations` e a repetição devolve o valor original. Teste novo nos dois sentidos; `go test -race` verde. Inclui as correções do PR #51 (conflito resolvido à mão). Evidência: commit `d2bd0da`; `convo_log_files/2026-12-05/LOG-026-review-fixes.md`.

### LOG-027

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Frontend
- **Tarefa / Módulo:** Tarefa 17 — loja e carteira de bilhetes (issue #27, spec 006)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 2 prompts e 3 respostas, em texto integral em `convo_log_files/2026-12-03/LOG-027-webapp-ticket-store-impl.md`. Contexto: spec 006 aprovada, contrato `ticketing.yaml` da tarefa 22, `web/`.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Loja e carteira com compra idempotente na UI e estado "indisponível"; 19 testes Vitest verdes (Node 25 e Node 20), lint e build OK; compra real pelo proxy com a mesma chave → 201 e 200. Erro do agente: `beforeEach` que devolvia o mock fazia falhar 2 testes (diagnóstico demorado). Faltam capturas de ecrã (T7), por isso fica em `implementation:in-progress`.
- **Evidência:** commit `ff5d905`; PR #53; `convo_log_files/2026-12-03/LOG-027-webapp-ticket-store-impl.md`
- **Revisão do PR #53 (2026-12-05):** 3 pedidos de alteração do Rafasta236 corrigidos: chave da compra pendente mantida em `sessionStorage` ao sair e voltar à loja; resposta não JSON mostra «Bilhetes temporariamente indisponíveis»; timeout cobre a leitura do corpo. 4 testes novos (falham com o código anterior); 24 verdes em Node 20; lint limpo. Evidência: commit `3e505a1`; `convo_log_files/2026-12-05/LOG-027-review-fixes.md`.

### LOG-028

- **Data:** 2026-12-03
- **Membro:** JLDuni
- **Fase SDLC:** Governance / SDD
- **Tarefa / Módulo:** T1 da spec `003-m3-live-tracking-ui` (`FR5`, `FR16`) — Inicialização de `.ai/003-m3-live-tracking-ui/prompt-log.md` e alinhamento de `.status`
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: ficheiros da spec `003-m3-live-tracking-ui` (`idea.md`, `plan.md`, `requirements.md`, `design.md`, `tasks.md`, `.status`) e `AGENTS.md`. Prompt: executar apenas a tarefa T1 de `tasks.md`, com confirmação de seguir o formato `.status` de `AGENTS.md` e usar o caminho `.ai/003-m3-live-tracking-ui/prompt-log.md`.
- **Autonomia:** 90%
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Agente detetou conflito inicial de `.status` inválido e ambiguidade no caminho de `prompt-log.md` antes de editar ficheiros; após confirmação humana, criou `.ai/003-m3-live-tracking-ui/prompt-log.md` com cabeçalho, template e entrada T1, marcou T1 como concluída em `tasks.md` e atualizou `.status` para `implementation:in-progress`.
- **Evidência:** `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-029

- **Data:** 2026-12-03
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Ticketing Domain
- **Tarefa / Módulo:** T2 da spec `003-m3-live-tracking-ui` (`FR16`, `AM-07`) — Calculadora configurável de estado de capacidade (`LOW`, `MEDIUM`, `FULL`) em `services/ticketing/internal/domain`
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: ficheiros da spec `003-m3-live-tracking-ui` (`idea.md`, `plan.md`, `requirements.md`, `design.md`, `tasks.md`, `.status`) e `AGENTS.md`. Prompt: executar a tarefa T2 de `tasks.md` sob `implementation:in-progress`, correr testes/linters, atualizar `tasks.md` e registar o prompt em `.ai/003-m3-live-tracking-ui/prompt-log.md`.
- **Autonomia:** 95%
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Criados `services/ticketing/internal/domain/occupancy.go` (limiares configuráveis via `OCCUPANCY_MEDIUM_THRESHOLD=50` e `OCCUPANCY_FULL_THRESHOLD=90`, cálculo de percentagem inteira, guarda de capacidade zero/negativa devolvendo `UNAVAILABLE`) e `services/ticketing/internal/domain/occupancy_test.go` (testes de fronteira 0%, 49%, 49.5%, 50%, 89%, 89.5%, 90%, 100%, >100%, capacidade zero/negativa e configuração por variáveis de ambiente). `gofmt`, `go vet ./...` e `go test -v ./...` em `services/ticketing` passaram sem erros.
- **Evidência:** `services/ticketing/internal/domain/occupancy.go`; `services/ticketing/internal/domain/occupancy_test.go`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-030

- **Data:** 2026-12-03
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Ticketing API
- **Tarefa / Módulo:** T3 da spec `003-m3-live-tracking-ui` (`FR16`, `IN-02`, `NFR7`) — Exposição do endpoint `GET /api/occupancy/{tripInstanceId}` no serviço `services/ticketing`
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: ficheiros da spec `003-m3-live-tracking-ui` (`.status`, `idea.md`, `requirements.md`, `plan.md`, `tasks.md`, `design.md`) e `AGENTS.md`. Prompt: executar apenas a tarefa T3 sob `implementation:in-progress`, correr testes e linters, atualizar `tasks.md`, atualizar `docs/AI_LOGS.md` e anexar a entrada em `.ai/003-m3-live-tracking-ui/prompt-log.md` sem commitar.
- **Autonomia:** 95%
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Adicionado `github.com/gin-gonic/gin v1.10.0` em `services/ticketing/go.mod`, implementado `OccupancyReader` e `MemoryOccupancyStore` em `services/ticketing/internal/store/occupancy.go`, implementado `OccupancyHandler` e router Gin (`GET /health` e `GET /api/occupancy/:tripInstanceId` com resposta `200` conforme `design.md` e `404` quando a viagem não existe) em `services/ticketing/internal/api/occupancy.go` e `router.go`, ligado arranque com logs estruturados `slog` em `services/ticketing/main.go`, e adicionados testes unitários/handler em `internal/api/occupancy_test.go` e `internal/store/occupancy_test.go`. `gofmt -l .`, `go vet ./...` e `go test -v -race ./...` em `services/ticketing` passaram sem erros.
- **Evidência:** `services/ticketing/internal/api/occupancy.go`; `services/ticketing/internal/api/router.go`; `services/ticketing/internal/api/occupancy_test.go`; `services/ticketing/internal/store/occupancy.go`; `services/ticketing/internal/store/occupancy_test.go`; `services/ticketing/main.go`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-031

- **Data:** 2026-12-05
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Core Domain
- **Tarefa / Módulo:** T4 da spec `003-m3-live-tracking-ui` (`FR5`, `FR6`–`FR8`, `AM-09`–`AM-11`, `MI-04`, `MI-09`) — Lógica de projeção de disrupções em viagens em `services/core/internal/domain`
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: ficheiros da spec `003-m3-live-tracking-ui` (`idea.md`, `design.md`, `tasks.md`, `requirements.md`, `plan.md`, `.status`) e `AGENTS.md`. Prompt: executar apenas a tarefa T4 sob `implementation:in-progress`, correr testes e linters, atualizar `tasks.md`, atualizar `docs/AI_LOGS.md` e anexar a entrada em `.ai/003-m3-live-tracking-ui/prompt-log.md` sem commitar.
- **Autonomia:** 95%
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Criados `services/core/internal/domain/trip_projection.go` (projeção de disrupções `ACTIVE` nos estados `ON_TIME`, `DELAYED`, `CANCELLED` e `DIVERTED`, normalização de timestamps para UTC, offset de atraso e override por paragem `AM-10`, marcação de paragens subsequentes `CANCELLED`, marcação `NOT_SERVED` / `DIVERTED_FROM_LINE` e `divertedToLine` `AM-11`, ignorando disrupções `RESOLVED` `MI-04` e aplicando precedência `CANCELLATION > DIVERSION > DELAY`) e `services/core/internal/domain/trip_projection_test.go` com testes unitários para os 4 estados e precedência. `gofmt -l .`, `go vet ./...` e `go test -v -race ./...` em `services/core` passaram sem erros.
- **Evidência:** `services/core/internal/domain/trip_projection.go`; `services/core/internal/domain/trip_projection_test.go`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-032

- **Data:** 2026-12-05
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Core API
- **Tarefa / Módulo:** T5 da spec `003-m3-live-tracking-ui` (`FR5`, `IN-02`, `NFR7`) — Exposição do endpoint público `GET /api/trips/{tripInstanceId}` em `services/core`
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: ficheiros da spec `003-m3-live-tracking-ui` (`idea.md`, `design.md`, `tasks.md`, `requirements.md`, `plan.md`, `.status`) e `AGENTS.md`. Prompt: executar apenas a tarefa T5 sob `implementation:in-progress`, correr testes e linters, atualizar `tasks.md`, atualizar `docs/AI_LOGS.md` e anexar a entrada em `.ai/003-m3-live-tracking-ui/prompt-log.md` sem commitar.
- **Autonomia:** 95%
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Criados `services/core/internal/store/trip.go` e `trip_test.go` (`TripReader`, `MemoryTripStore`, `ErrTripNotFound`), `services/core/internal/api/trips.go`, `router.go` e `trips_test.go` (`GET /health` e endpoint público `GET /api/trips/:tripInstanceId` devolvendo a instância e timeline projetada em UTC conforme `design.md`, `404` quando inexistente, `400` para ID vazio e `500` em falhas de store), e ligado em `services/core/main.go` preservando `/api/hello` e rotas estáticas `TST-05`. `gofmt -l .`, `go vet ./...` e `go test -v -race ./...` em `services/core` passaram sem erros.
- **Evidência:** `services/core/internal/api/trips.go`; `services/core/internal/api/router.go`; `services/core/internal/api/trips_test.go`; `services/core/internal/store/trip.go`; `services/core/internal/store/trip_test.go`; `services/core/main.go`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-033

- **Data:** 2026-12-05
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Frontend UI
- **Tarefa / Módulo:** T6 da spec `003-m3-live-tracking-ui` (`FR5`, `FR16`, `AM-08`, `MI-09`, `NFR1`, `NFR2`) — Construção da UI de acompanhamento de viagem em tempo real e estado de capacidade em `web/`
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: ficheiros da spec `003-m3-live-tracking-ui` (`idea.md`, `design.md`, `tasks.md`, `requirements.md`, `plan.md`, `.status`) e `AGENTS.md`. Prompt: executar apenas a tarefa T6 sob `implementation:in-progress`, correr testes e linters, atualizar `tasks.md`, atualizar `docs/AI_LOGS.md` e anexar a entrada em `.ai/003-m3-live-tracking-ui/prompt-log.md` sem commitar.
- **Autonomia:** 95%
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Adicionados clientes REST em `web/src/api/core.js` e `web/src/api/ticketing.js` (com timeout estrito de 2s e isolamento de erros para `capacityStatus: "UNAVAILABLE"`), utilitário de formatação UTC→`Europe/Lisbon` em `web/src/utils/time.js`, hook isolado de polling a cada 5s em `web/src/hooks/useTripTracking.js`, componentes `CapacityBadge` e `TripTrackingPage` em `web/src/components/CapacityBadge.jsx` e `web/src/pages/passenger/TripTrackingPage.jsx`, ligação em `web/src/App.jsx` e `web/src/pages/passenger/index.js`, e configuração de testes unitários/UI com `vitest`, `@testing-library/react`, `@testing-library/jest-dom` e `jsdom` (15 testes a passar). Detetado inicialmente erro ESLint `react-hooks/set-state-in-effect` no hook de polling e corrigido removendo `setState` síncrono dentro de `useEffect`. `npm run lint`, `npm test` e `npm run build` em `web/` passaram sem erros nem warnings.
- **Evidência:** `web/src/api/core.js`; `web/src/api/ticketing.js`; `web/src/utils/time.js`; `web/src/hooks/useTripTracking.js`; `web/src/components/CapacityBadge.jsx`; `web/src/pages/passenger/TripTrackingPage.jsx`; `web/src/App.jsx`; `web/src/pages/passenger/TripTrackingPage.test.jsx`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-034

- **Data:** 2026-12-05
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Governance
- **Tarefa / Módulo:** T7 da spec `003-m3-live-tracking-ui` (`FR5`, `FR16`, `NFR8`) — Verificação final de testes e linters, validação do registo de prompts (T1–T7) e fecho da fase de implementação
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: ficheiros da spec `003-m3-live-tracking-ui` (`idea.md`, `design.md`, `tasks.md`, `requirements.md`, `plan.md`, `.status`) e `AGENTS.md`. Prompt: executar apenas a tarefa final T7 sob `implementation:in-progress`, correr todos os testes e linters relevantes nos serviços/UI afetados, marcar T7 em `tasks.md`, atualizar `.status` para o estado concluído/revisão de `AGENTS.md`, atualizar `docs/AI_LOGS.md` e anexar a entrada T7 no final de `.ai/003-m3-live-tracking-ui/prompt-log.md` sem alterar entradas anteriores nem commitar.
- **Autonomia:** 95%
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Verificação completa sem erros nos módulos afetados: em `services/core` e `services/ticketing`, `gofmt -l .` limpo, `go vet ./...`, `go test -count=1 -race ./...` e `go build ./...` passaram (todos os pacotes com testes passaram); em `services/notification` (placeholder não afetado pela spec 003), `gofmt -l .` e `go vet ./...` passaram, enquanto `go build ./...` falha apenas por ausência da função `main` no placeholder. Em `web/`, `npm run lint`, `npm test` (3 ficheiros, 15 testes) e `npm run build` passaram. Confirmadas as entradas T1–T6 em `.ai/003-m3-live-tracking-ui/prompt-log.md` e anexada T7; T7 marcada em `tasks.md`; `.status` atualizado para `implementation:done` conforme `AGENTS.md`.
- **Evidência:** `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`; `.ai/sdd/specs/003-m3-live-tracking-ui/.status`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-035

- **Data:** 2026-12-07
- **Membro:** JLDuni
- **Fase SDLC:** Frontend / Design System
- **Tarefa / Módulo:** T8 da spec `003-m3-live-tracking-ui` (`FR5`, `FR16`, `AGENTS.md §9.6`) — Alinhamento visual da UI de acompanhamento em tempo real com `design/README.md` e `design/index.html`
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: `design/README.md`, `design/index.html`, `AGENTS.md §9.6`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md` e `web/`. Prompt: executar a tarefa T8 de `tasks.md` e correr os testes e linters.
- **Autonomia:** 95%
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** Fonte `Parkinsans` adicionada em `web/index.html`; tokens visuais aprovados (`#FAC85A`, `#191428`, `#F7F6F2`, `#FFFFFF`, `#625D72`, `#E6E3EC`, estados `#137A43`/`#9A5700`/`#B3261E`, e `#1F5FAD`/`#D7262E`/`#5FA334`/`#8C8C8C` apenas nos símbolos de linha `L1`–`L4`) aplicados em `web/src/App.css`, `web/src/App.jsx`, `web/src/components/CapacityBadge.jsx` e `web/src/pages/passenger/TripTrackingPage.jsx`, preservando as abas/rotas existentes (`Início`, `Bilhetes`, `Carteira` e `/trips/:id`) e todas as asserções Vitest; adicionados testes em `App.test.jsx` e `CapacityBadge.test.jsx`. `npm run lint`, `npm test` (9 ficheiros, 40 testes) e `npm run build` em `web/`, bem como `gofmt -l .`, `go vet ./...` e `go test -count=1 -race ./...` em `services/core` e `services/ticketing`, passaram sem erros.
- **Evidência:** `web/index.html`; `web/src/App.css`; `web/src/App.jsx`; `web/src/App.test.jsx`; `web/src/components/CapacityBadge.jsx`; `web/src/components/CapacityBadge.test.jsx`; `web/src/pages/passenger/TripTrackingPage.jsx`; `.ai/sdd/specs/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-036

- **Data:** 2026-12-08
- **Membro:** JLDuni
- **Fase SDLC:** Revisão / Integração
- **Tarefa / Módulo:** PR #63 — Live Trip Tracking (FR5, FR16)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Corrigir o arranque sem seed, alinhar os contratos e reutilizar a ocupação da spec 005. Verificar os serviços e o browser.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:** O Core serviu a viagem L3 com nove paragens e devolveu 404 para um UUID desconhecido. Os dois endpoints Ticketing devolveram o formato canónico. Chromium manteve o itinerário visível depois de parar Ticketing. Passaram testes Go com race, vet, 40 testes WebApp, lint, build e verificações YAML. A sandbox inicial bloqueava sockets locais. A verificação passou com acesso a loopback. A integração SQLite fica dependente do PR #56 e dos horários por paragem.
- **Evidência:** PR #63; [verificação HTTP e Chromium](../.ai/sdd/specs/003-m3-live-tracking-ui/implementation_summary_003_m3_live_tracking_ui.md#pr-63-review-verification); [prompt integral](../.ai/sdd/specs/003-m3-live-tracking-ui/prompt-log.md).
