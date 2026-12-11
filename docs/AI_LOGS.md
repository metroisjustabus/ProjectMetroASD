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

> **Redação dos prompts** — nos registos do João Canais, os prompts em `convo_log_files/` têm a
> redação revista (ortografia, clareza e tom). O pedido e as decisões são os mesmos, mas o texto não
> é uma transcrição literal (ver LOG-083).

## Resumo

> **Registos retroativos** — alguns campos continuam por confirmar pelos autores. Os tempos marcados
> `~N min (est.)` são estimativas retroativas feitas em 2026-12-11 a partir do âmbito e da evidência
> disponíveis; não foram medidos e devem ser interpretados separadamente dos tempos registados.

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
| [LOG-012](#log-012) | 2026-10-06 a 2026-10-13 | JLDuni / Rodrigo R. (por confirmar) | Setup / Estrutura | Estrutura inicial do repositório e sugestão de tech stack | POR COMPLETAR | POR COMPLETAR | ~60 min (est.) | `9aaeb4b`, `388ffaa`, `8223204`, `7656a97` |
| [LOG-013](#log-013) | 2026-10-27 | João Canais | Requisitos | Secção de participação da IA e decomposição do sistema em requirements.md | POR COMPLETAR | POR COMPLETAR | ~30 min (est.) | `242cf62` |
| [LOG-014](#log-014) | 2026-11-03 a 2026-11-10 | Rodrigo R. | DevOps / CI | Port de Python para Go/Gin + React/Vite, Dockerfile e CI Docker | POR COMPLETAR | POR COMPLETAR | ~180 min (est.) | `6fd5db1`, `a5bb38d`, `ce56adf`, `abc6b3f`; LOG-014 files |
| [LOG-015](#log-015) | 2026-11-10 | Rodrigo R. | Processo / Git | CODEOWNERS e conversão do plano Excel para Markdown | POR COMPLETAR | POR COMPLETAR | ~30 min (est.) | `f2e303f`, `f20691f` |
| [LOG-016](#log-016) | 2026-11-14 a 2026-11-16 | JLD43 (por confirmar) | DevOps / CD | Pipeline CD: build/push GHCR e deploy para dev | POR COMPLETAR | POR COMPLETAR | ~180 min (est.) | `8156f3d` … `710f902`, PR #9 |
| [LOG-017](#log-017) | 2026-11-17 | João Canais | Governance / IA | Regra AGENTS.md: seguir GITHUB_GUIDELINES e registar em AI_LOGS | POR COMPLETAR | POR COMPLETAR | ~15 min (est.) | `b738c52`, PR #15 |
| [LOG-018](#log-018) | 2026-11-24 | Sofia Saraiva | Documentação / Processo | Análise do estado do repo, registo retroativo de commits sem log e reorganização da documentação | Claude Code (Opus 5.5) | 75% | 30 min | commits `eabdcf5` e `46e33fa`, [PR #40](https://github.com/metroisjustabus/ProjectMetroASD/pull/40) |
| [LOG-019](#log-019) | 2026-11-25 | Sofia Saraiva | Arquitetura / Estrutura | Reorganização do repositório por componentes (`services/`, `web/`, `contracts/`) e `docs/architecture.md` | Claude Code (Opus 5.5) | 70% | 45 min | commit `219e0be`, [PR #41](https://github.com/metroisjustabus/ProjectMetroASD/pull/41) |
| [LOG-020](#log-020) | 2026-11-30 | João Canais | Processo / Git / CI-CD | Integração dos ramos na `main`, sincronização da `develop` e fluxo GitFlow nos workflows | Claude Code (Opus 5.5) | POR COMPLETAR | ~45 min (est.) | PR #43, #44, #45; LOG-020 file |
| [LOG-021](#log-021) | 2026-11-30 | João Canais | Planeamento | Divisão das tarefas 7–34 pelos 5 membros (issues + plano) | Claude Code (Opus 5.5) | POR COMPLETAR | ~45 min (est.) | PR #46; LOG-021 file |
| [LOG-022](#log-022) | 2026-12-03 | João Canais | Planeamento / SDD | Specs 003–007 (até `tasks:approved`) das tarefas 17, 22, 23, 24 e 32 | Claude Code (Opus 5.5) | POR COMPLETAR | ~90 min (est.) | `9554681`…`e81d08a`; cada spec no ramo da sua tarefa |
| [LOG-023](#log-023) | 2026-12-03 | João Canais | Design / WebApp | Guia de design visual comum da web app (spec 008, `plan:draft`) e pré-visualização em `design/` (raiz) | Claude Code (Opus 5.5) | POR COMPLETAR | ~90 min (est.) | Issue #48; `5ec14af`, PR #49 |
| [LOG-024](#log-024) | 2026-12-03 | João Canais | Implementação / Backend | Tarefa 22: compra idempotente, carteira e expiração de bilhetes (spec 003) | Claude Code (Opus 5.5) | POR COMPLETAR | ~45 min (est.) | `161bc13`, PR #50, `118d16b` |
| [LOG-025](#log-025) | 2026-12-03 | João Canais | Implementação / Backend | Tarefa 23: API de validação idempotente (spec 004) | Claude Code (Opus 5.5) | POR COMPLETAR | ~45 min (est.) | `3aa4f78`, PR #51, `5c36b3f` |
| [LOG-026](#log-026) | 2026-12-03 | João Canais | Implementação / Backend | Tarefa 24: ocupação dinâmica das viagens (spec 005) | Claude Code (Opus 5.5) | POR COMPLETAR | ~45 min (est.) | `fa4ff9c`, PR #52, `d2bd0da` |
| [LOG-027](#log-027) | 2026-12-03 | João Canais | Implementação / Frontend | Tarefa 17: loja e carteira de bilhetes na web app (spec 006) | Claude Code (Opus 5.5) | POR COMPLETAR | ~60 min (est.) | `ff5d905`, PR #53, `3e505a1` |
| [LOG-028](#log-028) | 2026-12-03 | JLDuni | Governance / SDD | T1 da spec 003 (`003-m3-live-tracking-ui`): inicializar `prompt-log.md` e alinhar `.status` | Antigravity (Gemini) | 90% | ~10 min (est.) | `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente |
| [LOG-029](#log-029) | 2026-12-03 | JLDuni | Ticketing / Domain | T2 da spec 003 (`FR16`, `AM-07`): calculadora configurável de capacidade e testes unitários | Antigravity (Gemini) | 95% | ~15 min (est.) | `services/ticketing/internal/domain/occupancy.go`; commit pendente |
| [LOG-030](#log-030) | 2026-12-03 | JLDuni | Ticketing / API | T3 da spec 003 (`FR16`, `IN-02`, `NFR7`): endpoint público `GET /api/occupancy/{tripInstanceId}`, store em memória, `/health` e testes HTTP | Antigravity (Gemini) | 95% | ~30 min (est.) | `services/ticketing/internal/api/occupancy.go`; commit pendente |
| [LOG-031](#log-031) | 2026-12-05 | JLDuni | Core / Domain | T4 da spec 003 (`FR5`, `FR6`–`FR8`, `AM-09`–`AM-11`, `MI-04`, `MI-09`): projeção de disrupções em instâncias de viagem e testes dos 4 estados | Antigravity (Gemini) | 95% | ~30 min (est.) | `services/core/internal/domain/trip_projection.go`; commit pendente |
| [LOG-032](#log-032) | 2026-12-05 | JLDuni | Core / API | T5 da spec 003 (`FR5`, `IN-02`, `NFR7`): endpoint público `GET /api/trips/{tripInstanceId}`, store em memória e testes de contrato | Antigravity (Gemini) | 95% | ~25 min (est.) | `services/core/internal/api/trips.go`; commit pendente |
| [LOG-033](#log-033) | 2026-12-03 a 2026-12-06 | Sofia Saraiva | DevOps / CI | Issue #17: CI para todos os serviços Go e build reproduzível (spec 010) | Claude Code (Opus 5.5) | 70% | 45 min | `convo_log_files/2026-12-03/LOG-033-ci-all-services.md`; commit `ceb7298` (local, sem push) |
| [LOG-034](#log-034) | 2026-12-06 | Sofia Saraiva | Implementação / Mensageria | Issue #31: RabbitMQ, contratos dos eventos, publishers e consumer (spec 011) | Claude Code (Opus 5.5) | 70% | 60 min | `convo_log_files/2026-12-06/LOG-034-rabbitmq-events.md`; commit `1ee3426`, PR #58 |
| [LOG-035](#log-035) | 2026-12-06 | Sofia Saraiva | Implementação / Backend | Issue #30: subscrições e preferências no Notification (spec 012) | Claude Code (Opus 5.5) | 75% | 40 min | `convo_log_files/2026-12-06/LOG-035-notification-subscriptions.md`; commit `9e312da` (local, sem push) |
| [LOG-036](#log-036) | 2026-12-06 | Sofia Saraiva | Implementação / Backend | Issue #28: match e deduplicação de notificações (spec 013) | Claude Code (Opus 5.5) | 75% | 40 min | `convo_log_files/2026-12-06/LOG-036-notification-matching.md`; commit `cb428c9`, PR #60 |
| [LOG-037](#log-037) | 2026-12-06 | Sofia Saraiva | Implementação / Backend | Issue #32: tolerância a falhas nas notificações (spec 014) | Claude Code (Opus 5.5) | 75% | 40 min | `convo_log_files/2026-12-06/LOG-037-notification-fault-tolerance.md`; commit `ab13016` (local, sem push) |
| [LOG-038](#log-038) | 2026-12-05 | JLDuni | Frontend / UI | T6 da spec 003 (`FR5`, `FR16`, `AM-08`, `MI-09`, `NFR1`, `NFR2`): `TripTrackingPage`, `CapacityBadge`, polling de 5s, formatação `Europe/Lisbon`, degradação graciosa e testes Vitest | Antigravity (Gemini) | 95% | ~60 min (est.) | `web/src/pages/passenger/TripTrackingPage.jsx`; commit pendente |
| [LOG-039](#log-039) | 2026-12-05 | JLDuni | Verificação / Governance | T7 da spec 003 (`FR5`, `FR16`, `NFR8`): verificação final dos testes/linters (`core`, `ticketing`, `web`), confirmação de `prompt-log.md` (T1–T7) e transição de `.status` para `implementation:done` | Antigravity (Gemini) | 95% | ~20 min (est.) | `.ai/sdd/specs/003-m3-live-tracking-ui/.status`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente |
| [LOG-040](#log-040) | 2026-12-07 | JLDuni | Frontend / Design System | T8 da spec 003 (`FR5`, `FR16`, `AGENTS.md §9.6`): alinhamento visual de `TripTrackingPage`, `CapacityBadge` e `App` com `design/README.md` e `design/index.html` (`Parkinsans`, `#FAC85A`, `#191428`) | Antigravity (Gemini) | 95% | ~30 min (est.) | `web/src/App.css`; `web/src/pages/passenger/TripTrackingPage.jsx`; `web/src/components/CapacityBadge.jsx`; commit pendente |
| [LOG-041](#log-041) | 2026-12-08 | JLDuni | Revisão / Integração | PR #63 — arranque Core e contratos FR5/FR16 | ChatGPT Work / Codex | POR COMPLETAR | ~20 min (est.) | [Evidência](../.ai/sdd/specs/003-m3-live-tracking-ui/implementation_summary_003_m3_live_tracking_ui.md#pr-63-review-verification) |
| [LOG-042](#log-042) | 2026-12-08 | JLDuni | Integração / Git | Conflito do PR #63 e verificação do arranque (FR5, FR16) | ChatGPT Work / Codex | POR COMPLETAR | ~15 min (est.) | [Registo da integração](../.ai/sdd/specs/003-m3-live-tracking-ui/prompt-log.md) |

| [LOG-043](#log-028) | 2026-12-03 | João Canais | Medição / Análise | Tarefa 32: script de métricas de IA e rascunho da análise (spec 007) | Claude Code (Opus 5.5) | POR COMPLETAR | ~30 min (est.) | `0890d82`, PR #54 |

| [LOG-044](#log-044) | 2026-12-08 | Rafael Gomes | DevOps / Implementação e testes | Deploy em Dev após o CI | ChatGPT Work / Codex | 60% | 15 min | [Issue #12](https://github.com/metroisjustabus/ProjectMetroASD/issues/12), [spec e evidência](../.ai/sdd/specs/015-dev-cicd/tasks.md) |
| [LOG-045](#log-045) | 2026-12-07 | JLDuni | Implementação / Frontend | Tarefa 18, T2 — acesso Staff (FR14, FR15) | ChatGPT Work / Codex | POR COMPLETAR | ~25 min (est.) | [Prompt log da Tarefa 18](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md) |
| [LOG-046](#log-046) | 2026-12-07 | JLDuni | Implementação / Frontend | Tarefa 18, T3 — inspeção de bilhetes (FR14) | ChatGPT Work / Codex | POR COMPLETAR | ~40 min (est.) | [Prompt log da Tarefa 18](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md) |
| [LOG-047](#log-047) | 2026-12-08 | JLDuni | Integração / Git | Conflitos Staff e tracking (FR5, FR14–FR16) | ChatGPT Work / Codex | POR COMPLETAR | ~20 min (est.) | [Registo da integração](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md) |
| [LOG-048](#log-048) | 2026-12-08 | JLDuni | Implementação / Frontend | Tarefa 18, T4 — ocupação da viagem (FR15) | ChatGPT Work / Codex | POR COMPLETAR | ~30 min (est.) | [Prompt log da Tarefa 18](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md) |
| [LOG-049](#log-049) | 2026-12-08 | JLDuni | Verificação / Frontend | Tarefa 18, T5 — resiliência e apresentação (FR14, FR15) | ChatGPT Work / Codex | POR COMPLETAR | ~30 min (est.) | [Prompt log da Tarefa 18](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md) |
| [LOG-050](#log-050) | 2026-12-08 | JLDuni | Verificação / Integração | Tarefa 18, T6 — verificação final (FR14, FR15) | ChatGPT Work / Codex | POR COMPLETAR | ~20 min (est.) | [Verificação T6](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md#t6-verification-fr14-fr15-nfr1-nfr8) |
| [LOG-051](#log-051) | 2026-12-07 | JLDuni | SDD / Verificação | Tarefa 18, T1 — integração Staff (FR14, FR15) | ChatGPT Work / Codex | POR COMPLETAR | ~10 min (est.) | [Prompt log da Tarefa 18](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md) |
| [LOG-052](#log-052) | 2026-12-08 | JLDuni | Integração / Git | Conflito entre registos Staff e métricas de IA (FR14, FR15) | ChatGPT Work / Codex | POR COMPLETAR | ~15 min (est.) | [Registo da integração](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md) |
| [LOG-055](#log-055) | 2026-12-04 | Rafael Gomes | Planeamento / Implementação / Testes | Login e registo na WebApp | ChatGPT Work / Codex | 85% | 60 min | [Issue #20](https://github.com/metroisjustabus/ProjectMetroASD/issues/20), [registo local](../convo_log_files/2026-12-04/LOG-055-authentication-planning.md) |
| [LOG-056](#log-056) | 2026-12-07 | Rafael Gomes | Planeamento / SDD / Implementação e testes | Consulta pública da rede na WebApp | ChatGPT Work / Codex | 80% | 40 min | [Issue #16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16), [Registo](../convo_log_files/2026-12-07/LOG-056-webapp-network-consultation-planning.md) |
| [LOG-053](#log-053) | 2026-12-04 a 2026-12-08 | Rafael Gomes | Planeamento / Implementação / Testes | API de leitura da rede no Core | ChatGPT Work / Codex | 80% | 45–60 min | [Issue #24](https://github.com/metroisjustabus/ProjectMetroASD/issues/24), [commit `1364ce8`](https://github.com/metroisjustabus/ProjectMetroASD/commit/1364ce80d09b1368ae71386c1dc2edf2b64b041d), [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56), [registo local](../convo_log_files/2026-12-04/LOG-053-core-network-read-planning.md) |
| [LOG-054](#log-054) | 2026-12-05 a 2026-12-08 | Rafael Gomes | Planeamento / Implementação / Testes | Recálculo de chegadas por atraso | ChatGPT Work / Codex | 80% | 80 min | [Issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26), [registo local](../convo_log_files/2026-12-05/LOG-054-trip-delay-planning.md) |
| [LOG-057](#log-057) | 2026-12-05 | Rafael Gomes | Planeamento / Implementação / Testes | Cancelamentos e desvios no Core | ChatGPT Work / Codex | 75% | 60 min | [Issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22), [registo local](../convo_log_files/2026-12-05/LOG-057-trip-disruptions-planning.md) |
| [LOG-058](#log-058) | 2026-12-08 | Rafael Gomes | Implementação e testes | Seleção de partidas no Live Tracking | ChatGPT Work / Codex | 80% | 30 min | [Issue #21](https://github.com/metroisjustabus/ProjectMetroASD/issues/21), [registo da sessão](../convo_log_files/2026-12-08/LOG-058-live-tracking-origem-destino.md) |
| [LOG-059](#log-059) | 2026-12-08 | João Canais | Implementação / Frontend / DevOps | HTTPS para o login e estrutura da WebApp segundo o design (spec 017, FR1, NFR6) | Claude Code (Opus 5.5) | 80% | 30 min | `convo_log_files/2026-12-08/LOG-059-webapp-shell-https.md` |
| [LOG-060](#log-060) | 2026-12-08 | João Canais | Implementação / Backend / DevOps | Horário completo por paragem no seed do Core e script de dados de demonstração (spec 018, FR4, FR5, FR7, FR8, FR10, FR15) | Claude Code (Opus 5.5) | 85% | 20 min | `convo_log_files/2026-12-08/LOG-060-demo-seed.md` |
| [LOG-061](#log-061) | 2026-12-09 | Rafael Gomes | Implementação e testes | Disponibilidade do percurso no planeador em caso de desvio ou cancelamento (FR7, FR8) | ChatGPT Work / Codex | Por confirmar | ~30 min (est.) | [Issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22), [PR #79](https://github.com/metroisjustabus/ProjectMetroASD/pull/79) |

| [LOG-072](#log-072) | 2026-12-09 | João Canais | DevOps / CD | Ambiente de dev na VM do DEI com a app completa, acesso por Tailscale (spec 023, NFR4, NFR5, NFR7) | Claude Code (Opus 5.5) | 75% | 30 min | `convo_log_files/2026-12-09/LOG-072-dev-vm-deploy.md`, `docs/deploy-dev-vm.md` |
| [LOG-073](#log-073) | 2026-12-09 | João Canais | DevOps / CD | Acesso público à app de dev por Tailscale Funnel, com certificado válido (spec 023, DV-08, FR1, NFR6) | Claude Code (Opus 5.5) | 80% | 10 min | `convo_log_files/2026-12-09/LOG-073-dev-vm-funnel.md`, `docs/deploy-dev-vm.md` |
| [LOG-078](#log-078) | 2026-12-09 | João Canais | Implementação / Backend | Atrasos registados pelo staff e publicação dos eventos de perturbação do Core (spec 027, FR6, FR9, NFR6) | Claude Code (Opus 5.5) | 85% | 20 min | [Issue #81](https://github.com/metroisjustabus/ProjectMetroASD/issues/81), `convo_log_files/2026-12-09/LOG-078-core-delay-events.md` |
| [LOG-079](#log-079) | 2026-12-09 | João Canais | Implementação / Frontend | Interface do staff para gerir atrasos, cancelamentos e desvios (spec 028, FR6, FR7, FR8) | Claude Code (Opus 5.5) | 85% | 15 min | [Issue #82](https://github.com/metroisjustabus/ProjectMetroASD/issues/82), `convo_log_files/2026-12-09/LOG-079-webapp-staff-disruptions.md` |
| [LOG-080](#log-080) | 2026-12-09 | João Canais | Implementação / Backend / Frontend | Subscrições e preferências de notificação na WebApp, através do Core (spec 029, FR18, FR19, NFR1) | Claude Code (Opus 5.5) | 85% | 15 min | [Issue #83](https://github.com/metroisjustabus/ProjectMetroASD/issues/83), `convo_log_files/2026-12-09/LOG-080-webapp-notification-preferences.md` |
| [LOG-075](#log-075) | 2026-12-09 | João Canais | Implementação / Frontend | Completa a área de notificações da Sofia (#62): via Core e na navegação atual (spec 025, issue #62, FR20, NFR1) | Claude Code (Opus 5.5) | 85% | 5 min | [Issue #62](https://github.com/metroisjustabus/ProjectMetroASD/issues/62), `convo_log_files/2026-12-09/LOG-075-webapp-notifications.md` |
| [LOG-076](#log-076) | 2026-12-08 | Sofia Saraiva | Implementação / Frontend | Issue #62: área de notificações do passageiro na web app (spec 015) | Claude Code (Opus 5.5) | 65% | 60 min | commit `7b6116a` |
| [LOG-081](#log-081) | 2026-12-09 | João Canais | Implementação / Frontend | Nível de ocupação em cada partida do planeador de viagens (spec 030, FR16, FR17, NFR1) | Claude Code (Opus 5.5) | 90% | 10 min | [Issue #84](https://github.com/metroisjustabus/ProjectMetroASD/issues/84), `convo_log_files/2026-12-09/LOG-081-webapp-planner-occupancy.md` |
| [LOG-067](#log-067) | 2026-12-09 | João Canais | Verificação / Documentação | Fecho da issue #23 (Compra e expiração de bilhetes): critérios de aceitação ligados aos testes (FR10, FR12, NFR3) | Claude Code (Opus 5.5) | 95% | 5 min | [Issue #23](https://github.com/metroisjustabus/ProjectMetroASD/issues/23), PR #50, `convo_log_files/2026-12-09/LOG-067-ticketing-purchase-closure.md` |
| [LOG-068](#log-068) | 2026-12-09 | João Canais | Verificação / Documentação | Fecho da issue #29 (API de validação idempotente): critérios de aceitação ligados aos testes (FR13, NFR3) | Claude Code (Opus 5.5) | 95% | 5 min | [Issue #29](https://github.com/metroisjustabus/ProjectMetroASD/issues/29), PR #51, `convo_log_files/2026-12-09/LOG-068-ticketing-validation-closure.md` |
| [LOG-069](#log-069) | 2026-12-09 | João Canais | Verificação / Documentação | Fecho da issue #33 (Ocupação dinâmica das viagens): critérios de aceitação ligados aos testes (FR15, FR17) | Claude Code (Opus 5.5) | 95% | 5 min | [Issue #33](https://github.com/metroisjustabus/ProjectMetroASD/issues/33), PR #52, `convo_log_files/2026-12-09/LOG-069-ticketing-occupancy-closure.md` |
| [LOG-070](#log-070) | 2026-12-09 | João Canais | Verificação / Frontend | Fecho da issue #27 (loja e carteira de bilhetes): verificação no Chrome e critérios ligados à evidência (spec 006, FR10, FR11) | Claude Code (Opus 5.5) | 95% | 5 min | [Issue #27](https://github.com/metroisjustabus/ProjectMetroASD/issues/27), PR #53, `convo_log_files/2026-12-09/LOG-070-webapp-ticket-store-closure.md` |
| [LOG-082](#log-082) | 2026-12-09 | João Canais | Implementação / Mensageria | A Ticketing publica TicketPurchased e TicketExpired (spec 024, issue #31, FR10, FR12, NFR1, NFR6) | Claude Code (Opus 5.5) | 85% | 5 min | [Issue #31](https://github.com/metroisjustabus/ProjectMetroASD/issues/31), `convo_log_files/2026-12-09/LOG-082-ticketing-events.md` |
| [LOG-077](#log-077) | 2026-12-09 | João Canais | Implementação / Frontend | Seletores próprios (dropdown, calendário, hora) e paragem por linha (spec 026, issue #113, FR2, FR3, FR5, FR14) | Claude Code (Opus 5.5) | 85% | 5 min | [Issue #113](https://github.com/metroisjustabus/ProjectMetroASD/issues/113), `convo_log_files/2026-12-09/LOG-077-webapp-pickers.md` |
| [LOG-083](#log-083) | 2026-12-10 | João Canais | Documentação / Governance | Revisão da redação dos prompts nos registos do João Canais | Claude Code (Opus 5.5) | 90% | 5 min | `convo_log_files/2026-12-10/LOG-083-prompt-wording.md` |
| [LOG-071](#log-071) | 2026-12-09 | João Canais | Medição / Análise | Atualização das métricas e da análise do uso de IA (spec 007, AGENTIC) | Claude Code (Opus 5.5) | 85% | 10 min | [Issue #38](https://github.com/metroisjustabus/ProjectMetroASD/issues/38), `convo_log_files/2026-12-09/LOG-071-ai-metrics-update.md` |


| [LOG-074](#log-074) | 2026-12-08 | Rodrigo Rodrigues | Implementação / Infra | Tarefa 30: Logs e observabilidade centralizados (NFR7) | Claude (Opus) | 80% | 45 min | commit pendente; PR pendente |

| [LOG-062](#log-062) | 2026-12-08 | Rodrigo Rodrigues | Implementação / Infra | Tarefa 5: Dockerfiles independentes por serviço (spec 009) | Claude Code (Opus 5.5) | POR COMPLETAR | ~60 min (est.) | commit pendente; PR pendente |
| [LOG-100](#log-100) | 2026-12-08 | Rodrigo Rodrigues | Documentação / Processo | Tarefa 31: Arquitetura, Traceability e CI/CD (PROCESS) | Claude (Opus) | 90% | 30 min | commit `bb28914`; [PR #80](https://github.com/metroisjustabus/ProjectMetroASD/pull/80) |
| [LOG-089](#log-089) | 2026-12-10 | JLDuni | Verificação / Integração | Issue #91, T2 — falha e recuperação de Notification (NFR1, NFR2) | ChatGPT Work / Codex | POR COMPLETAR | ~30 min (est.) | [LOG-089 report](../test-evidence/issue-91/T2-notification-recovery.md) |
| [LOG-090](#log-090) | 2026-12-11 | JLDuni | Verificação / Integração | Issue #91, T3 — falha e recuperação de Ticketing (NFR1, NFR2) | ChatGPT Work / Codex | POR COMPLETAR | ~30 min (est.) | [LOG-090 report](../test-evidence/issue-91/T3-ticketing-recovery.md) |
| [LOG-091](#log-091) | 2026-12-11 | JLDuni | Verificação / Integração | Issue #91, T4 — idempotência de compra e validação (NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~45 min (est.) | [LOG-091 report](../test-evidence/issue-91/T4-ticketing-idempotency.md) |
| [LOG-092](#log-092) | 2026-12-11 | JLDuni | Verificação / Integração | Issue #91, T5 — deduplicação de notificações (NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~30 min (est.) | [LOG-092 report](../test-evidence/issue-91/T5-notification-deduplication.md) |
| [LOG-093](#log-093) | 2026-12-11 | JLDuni | Verificação / Integração | Issue #91, T6 — repetição e evidência para #34 (NFR1–NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~30 min (est.) | [LOG-093 report](../test-evidence/issue-91/T6-handoff.md) |
| [LOG-094](#log-094) | 2026-12-11 | JLDuni | Documentação / Verificação | Issue #91 — consolidação das evidências T1–T6 (NFR1–NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~30 min (est.) | [Índice de evidências](../test-evidence/issue-91/README.md) |
| [LOG-095](#log-095) | 2026-12-10 | JLDuni | SDD / Verificação | Issue #91, T1 — baseline local (NFR1–NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~20 min (est.) | [LOG-095 report](../test-evidence/issue-91/T1-baseline.md) |
| [LOG-096](#log-096) | 2026-12-10 | JLDuni | Verificação / Integração | Issue #91, T1 — baseline local (NFR1–NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~15 min (est.) | [LOG-096 report](../test-evidence/issue-91/T1-baseline.md) |
| [LOG-097](#log-097) | 2026-12-10 | JLDuni | Integração / Verificação | Issue #91, T1 — baseline verificada após merge (NFR1–NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~15 min (est.) | [LOG-097 report](../test-evidence/issue-91/T1-baseline.md) |
| [LOG-098](#log-098) | 2026-12-11 | JLDuni | Integração / Verificação | Issue #91, revisão do PR #119 (NFR1–NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~20 min (est.) | [Execução do launcher](../test-evidence/issue-91/launcher-review-run.md) |
| [LOG-101](#log-101) | 2026-12-11 | JLDuni | Verificação / Testes | Issue #93, T1 — piloto de mutação (NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~20 min (est.) | `convo_log_files/2026-12-11/LOG-101-issue-93-t1-mutation-pilot.md` |
| [LOG-102](#log-102) | 2026-12-11 | JLDuni | Verificação / Testes | Issue #93, T2 — baseline Ticketing (NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~20 min (est.) | `convo_log_files/2026-12-11/LOG-102-issue-93-t2-baseline.md` |
| [LOG-103](#log-103) | 2026-12-11 | JLDuni | Verificação / Testes | Issue #93, T3 — campanha de mutação (NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~60 min (est.) | `convo_log_files/2026-12-11/LOG-103-issue-93-t3-campaign.md` |
| [LOG-104](#log-104) | 2026-12-11 | JLDuni | Verificação / Testes | Issue #93, T4 — análise e reforço de testes (NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~45 min (est.) | `convo_log_files/2026-12-11/LOG-104-issue-93-t4-effectiveness.md` |
| [LOG-105](#log-105) | 2026-12-11 | JLDuni | Verificação / Testes | Issue #93, T5 — reprodução e entrega (NFR3) | ChatGPT Work / Codex | POR COMPLETAR | ~20 min (est.) | `convo_log_files/2026-12-11/LOG-105-issue-93-t5-handoff.md` |
| [LOG-106](#log-106) | 2026-12-11 | JLDuni | Integração / Verificação | Issue #93, revisão do PR #120 (NFR3, NFR8) | ChatGPT Work / Codex | POR COMPLETAR | ~20 min (est.) | [Evidência](../test-evidence/issue-93/pr-120-review.md) |
| [LOG-063](#log-063) | 2026-12-09 a 2026-12-10 | Rafael Gomes | Planeamento SDD / Implementação / Integração | Sign in com retorno à ação de bilhetes (FR1, FR10, FR11) | ChatGPT Work / Codex | 85% | 20 min | [Issue #85](https://github.com/metroisjustabus/ProjectMetroASD/issues/85), [PR #96](https://github.com/metroisjustabus/ProjectMetroASD/pull/96), [registo da sessão](../convo_log_files/2026-12-10/LOG-063-sign-in-return-integration.md) |
| [LOG-064](#log-064) | 2026-12-09 a 2026-12-10 | Rafael Gomes | Planeamento SDD / Implementação / Integração | Gestão Staff de rede, horários e capacidade (P7, FR2–FR4, FR15–FR17) | ChatGPT Work / Codex | 80% | 40 min | [Issue #86](https://github.com/metroisjustabus/ProjectMetroASD/issues/86), [PR #99](https://github.com/metroisjustabus/ProjectMetroASD/pull/99), [registo da sessão](../convo_log_files/2026-12-10/LOG-064-staff-network-management-integration.md) |
| [LOG-065](#log-065) | 2026-12-09 a 2026-12-10 | Rafael Gomes | Planeamento SDD / Implementação / Integração | QR Code na carteira (FR11, FR13) | ChatGPT Work / Codex | 90% | 15 min | [Issue #87](https://github.com/metroisjustabus/ProjectMetroASD/issues/87), [PR #97](https://github.com/metroisjustabus/ProjectMetroASD/pull/97), [registo da sessão](../convo_log_files/2026-12-10/LOG-065-wallet-qr-integration.md) |
| [LOG-066](#log-066) | 2026-12-09 a 2026-12-10 | Rafael Gomes | Planeamento SDD / Implementação / Integração | Validação Staff por QR (FR13, FR14, FR17) | ChatGPT Work / Codex | 85% | 30 min | [Issue #88](https://github.com/metroisjustabus/ProjectMetroASD/issues/88), [PR #98](https://github.com/metroisjustabus/ProjectMetroASD/pull/98), [registo da sessão](../convo_log_files/2026-12-10/LOG-066-staff-ticket-validation-integration.md) |
| [LOG-107](#log-107) | 2026-12-10 | Rafael Gomes | Revisão | Revisão dos PRs do João Canais (NFR8) | ChatGPT Work / Codex | 75% | 30 min | [registo da sessão](../convo_log_files/2026-12-10/LOG-107-review-joao-canais.md) |
| [LOG-108](#log-108) | 2026-12-10 | Rafael Gomes | Integração / Operações | Merge, fecho de issues e verificação de deploy de develop (NFR5, NFR7, NFR8) | ChatGPT Work / Codex | 90% | 20 min | [registo da sessão](../convo_log_files/2026-12-10/LOG-108-integration-merge-deploy.md) |
| [LOG-109](#log-109) | 2026-12-10 | Rafael Gomes | Revisão | Revisão dos PRs de layonxd (NFR5, NFR7, PROCESS) | ChatGPT Work / Codex | 75% | 20 min | [registo da sessão](../convo_log_files/2026-12-10/LOG-109-review-layonxd.md) |
| [LOG-110](#log-110) | 2026-12-11 | Rafael Gomes | Integração / Verificação | Correção da numeração dos registos no PR #121 (NFR8) | ChatGPT Work / Codex | POR COMPLETAR | ~10 min (est.) | [PR #121](https://github.com/metroisjustabus/ProjectMetroASD/pull/121) |
| [LOG-085](#log-085) | 2026-12-10 | Sofia Saraiva | Testes / Segurança | Issue #92: gosec, npm audit e teste de carga k6 de compra e validação (spec 031) | Claude Code (Opus 5.5) | 75% | 25 min | ramo `feature/M3-security-load-tests` |
| [LOG-111](#log-111) | 2026-12-11 | João Canais | Testes / Segurança / Implementação | Revisão de segurança, correção de oito problemas e capítulo de segurança do relatório (spec 031, issue #92, NFR1, NFR3, NFR8) | Claude Code (Opus 5.5) | POR COMPLETAR | ~120 min (est.) | [seguranca.md](report/seguranca.md); PR #118 |
| [LOG-084](#log-084) | 2026-12-10 | Sofia Saraiva | Verificação / Governance | Issue #94: revisão do estado de todas as specs e fecho das concluídas | Claude Code (Opus 5.5) | 80% | 20 min | ramo `feature/M3-sdd-specs-review` |
| [LOG-112](#log-112) | 2026-12-11 | João Canais | SDD / Documentação | Atualização do estado das specs depois dos PRs #67, #68, #80, #119 e #120 (issue #94, NFR8) | Claude Code (Opus 5.5) | POR COMPLETAR | ~30 min (est.) | [estado-specs.md](report/estado-specs.md); PR #117 |
| [LOG-113](#log-113) | 2026-12-11 | João Canais | Deploy / Segurança | O deploy passa a aplicar o Caddyfile novo na VM (spec 031, issue #92, NFR5) | Claude Code (Opus 5.5) | POR COMPLETAR | ~30 min (est.) | [seguranca.md](report/seguranca.md); PR #124 |
| [LOG-114](#log-114) | 2026-12-11 | João Canais | Deploy / Infra | Estratégia Blue/Green e ambiente de produção (spec 036, issue #36, NFR5, NFR7) | Claude Code (Opus 5.5) | POR COMPLETAR | ~120 min (est.) | [estrategia-deployment.md](report/estrategia-deployment.md); PR #126 |
| [LOG-115](#log-115) | 2026-12-11 | JLDuni | Verificação / Diagnóstico | Spec 035, T1 — sincronização da rede Staff e Passageiro (FR2–FR5, FR7, FR9, FR20, NFR8) | ChatGPT Work / Codex | POR COMPLETAR | ~45 min (est.) | [Evidência](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T1-reproduction.md) |
| [LOG-116](#log-116) | 2026-12-11 | JLDuni | Verificação | Spec 035, T2 — propagação da rede no Core (FR2–FR5, NFR8) | ChatGPT Work / Codex | POR COMPLETAR | ~45 min (est.) | [Evidência](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T2-core-propagation.md) |
| [LOG-117](#log-117) | 2026-12-11 | JLDuni | Implementação / Verificação | Spec 035, T3 — mapas de passageiro e vigência no Staff (FR2, FR4, NFR8) | ChatGPT Work / Codex | POR COMPLETAR | ~60 min (est.) | [Evidência](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T3-passenger-maps.md) |
| [LOG-118](#log-118) | 2026-12-11 | JLDuni | Implementação / Verificação | Spec 035, T4 — identificação da linha no aviso de cancelamento (FR7, FR9, FR20, NFR8) | ChatGPT Work / Codex | POR COMPLETAR | ~30 min (est.) | [Evidência](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T4-cancellation-line.md) |
| [LOG-119](#log-119) | 2026-12-11 | JLDuni | Verificação | Spec 035, T5 — verificação integrada (FR2–FR5, FR7, FR9, FR20, NFR8) | ChatGPT Work / Codex | POR COMPLETAR | ~90 min (est.) | [Evidência](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T5-integrated-verification.md) |
| [LOG-120](#log-120) | 2026-12-11 | João Canais | Implementação / Verificação | Spec 035, T5 — data de serviço no acompanhamento da viagem e integração na develop (FR5, NFR8) | Claude Code (Opus 5.5) | POR COMPLETAR | ~45 min (est.) | [Evidência](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T5-integrated-verification.md#r4-follow-up-2026-12-11) |
| [LOG-121](#log-121) | 2026-12-11 | Rodrigo R | Testes | Spec 037, T1–T5 — suite E2E com Playwright (NFR8, FR10, FR11, FR16) | Claude | 60 | 180 | [Spec 037](../.ai/sdd/specs/037-e2e-playwright/tasks.md) |
| [LOG-122](#log-122) | 2026-12-11 | João Canais | Testes / Revisão | Spec 037 — correções da revisão do PR #131 (NFR8) | Claude Code (Opus 5.5) | POR COMPLETAR | ~45 min (est.) | [Spec 037](../.ai/sdd/specs/037-e2e-playwright/tasks.md) |
| [LOG-123](#log-123) | 2026-12-11 | Rafael Gomes | Implementação / Testes | Spec 017 — ajuste visual da página inicial (SH-05, FR5) | ChatGPT / Codex | POR COMPLETAR | ~20 min (est.) | [Registo](../convo_log_files/2026-12-11/LOG-123-home-hero-layout.md) |
| [LOG-124](#log-124) | 2026-12-11 | Rafael Gomes | Implementação / Testes | Specs 017, 020, 022, 026 — refinamentos da WebApp e pré-visualização local (FR5, FR13, NFR8) | ChatGPT / Codex | POR COMPLETAR | ~30 min (est.) | [Registo](../convo_log_files/2026-12-11/LOG-124-ui-preview-refinements.md) |
| [LOG-125](#log-125) | 2026-12-11 | João Canais | Implementação | Spec 038 — tentativas de login restantes e contagem do bloqueio (FR1, NFR6) | Claude Code (Opus 5.5) | POR COMPLETAR | POR COMPLETAR | [Spec 038](../.ai/sdd/specs/038-login-attempts-feedback/tasks.md) |
| [LOG-126](#log-126) | 2026-12-11 | Rafael Gomes | Documentação | Disponibilização do relatório em versão incompleta (issue #35; PROCESS) | ChatGPT / Codex | POR COMPLETAR | ~15 min (est.) | [Registo](../convo_log_files/2026-12-11/LOG-126-report-incomplete-publication.md) |
| [LOG-127](#log-127) | 2026-12-11 | JLDuni | Documentação / Edição | Tradução inglesa e condensação do relatório final | Zed coding agent (GPT-6 Luna) | 95% (estimativa) | ~60 min (est.) | [Relatório e registo](../convo_log_files/2026-12-11/LOG-127-report-english-concision.md) |
| [LOG-128](#log-128) | 2026-12-11 | JLDuni | Documentação / Métricas | Estimativas retroativas de esforço humano e atualização da tabela do relatório | Zed coding agent (GPT-6 Luna) | 95% (estimativa) | ~15 min (est.) | `docs/AI_LOGS.md`; `docs/report/Relatorio_Final_MetroIsJustABus.tex`; `convo_log_files/2026-12-11/LOG-128-retroactive-effort-estimates.md` |
| [LOG-129](#log-129) | 2026-12-11 | JLDuni | Documentação / Métricas | Consolidação de aliases de autores na tabela de esforço do relatório | Zed coding agent (GPT-6 Luna) | 95% (estimativa) | ~10 min (est.) | `docs/report/Relatorio_Final_MetroIsJustABus.tex`; `convo_log_files/2026-12-11/LOG-129-merge-effort-author-aliases.md` |
| [LOG-130](#log-130) | 2026-12-11 | João Canais | Documentação / Demonstração | README do repositório e vídeos de demonstração (desktop e mobile, passageiro vs Staff) | Claude Code (Claude Opus 5.5) | 85% | ~25 min | `README.md`; `docs/demo/`; `convo_log_files/2026-12-11/LOG-130-readme-demo-videos.md` |

## Registos detalhados

### LOG-001

- **Data:** 2026-10-10
- **Membro:** João Canais
- **Fase SDLC:** Requisitos
- **Tarefa / Módulo:** Extração de ambiguidades do PDF
- **Ferramenta IA:** Gemini 3.5 Pro
- **Prompt / Contexto:** Prompt: 'Analisa o enunciado do projeto e lista as ambiguidades encontradas, identificadas como AM-XX.'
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
- **Prompt / Contexto:** Implementar uma chave de idempotência no endpoint `/tickets/validate`.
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
- **Prompt / Contexto:** Contexto: requirements.md, Dados_Seed, Diretivas GitHub. Prompt: 'Cria o ficheiro AGENTS.md com as regras de arquitetura, de idempotência (NFR3) e dos schemas da base de dados.'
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
- **Prompt / Contexto:** Contexto: Dados_Seed, mapa Rede Metrobus, requirements.md (AM-01..07). Prompt: 'Define os dados seed, usando apenas tabelas.'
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
- **Prompt / Contexto:** Contexto: Diretivas_GIT_HUB_FLOW, Guia_Reg_IA. Prompt: 'Cria o ficheiro GITHUB_GUIDELINES.md com as normas definidas no Excel.'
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
- **Tempo humano:** 60 min (estimativa retroativa)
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
- **Tempo humano:** 30 min (estimativa retroativa)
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
- **Tempo humano:** 180 min (estimativa retroativa)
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
- **Tempo humano:** 30 min (estimativa retroativa)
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
- **Tempo humano:** 180 min (estimativa retroativa)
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
- **Tempo humano:** 15 min (estimativa retroativa)
- **Resultado / Erros:** POR COMPLETAR
- **Evidência:** commit `b738c52`; PR #15

### LOG-018

- **Data:** 2026-11-24 a 2026-11-25
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Documentação / Processo
- **Tarefa / Módulo:** Análise do estado do repositório face ao enunciado; registo  dos commits sem entrada no AI_LOGS; reorganização de `convo_log_files/`; limpeza e estruturação da documentação (branch `feature/M3-structuring-docs`)
- **Ferramenta IA:** Claude
- **Prompt / Contexto:** Contexto: enunciado do projeto (PDF), AGENTS.md, histórico git, `docs/`, `convo_log_files/`. Resumo: avaliar onde está o projeto; marcar como "por completar" os commits feitos sem log; mover as conversas de `convo_log_files/3/11/` para a convenção `AAAA-MM-DD/LOG-NNN-*.md`; não alterar LOG-003 e LOG-005 (exemplos). Depois: renomear `docs/excels/` para `docs/planning/` com extensão `.md`, mover o CODEOWNERS, apagar duplicados, preencher os ficheiros vazios e atualizar os estados do plano, confirmando cada passo com a humana antes de mover ficheiros.
- **Autonomia:** 75%
- **Tempo humano:** 30 min
- **Resultado / Erros:** Criadas entradas LOG-012 a LOG-017 (por completar) a partir do histórico git; conversas do port para Go movidas para `convo_log_files/2026-11-03/` e associadas a LOG-014. `docs/excels/` → `docs/planning/*.md` (referências atualizadas em AGENTS.md, GITHUB_GUIDELINES.md e AI_LOGS.md; registos históricos não alterados). CODEOWNERS movido para `.github/` (antes estava em `.github/workflows/`, onde o GitHub o ignora) e caminhos `/src/`, `/tests/` corrigidos para `/backend/`, `/frontend/`. Apagados `docs/teckStack.md` (duplicado), `.github/workflows/requirements.txt` e o bloco Python comentado do Dockerfile. Preenchidos `.ai/steering/*`, `docs/deliveries.md` e o template `000-feature-example` só com conteúdo já existente nos documentos do projeto. Estados de `Plano_Tarefas.md` e `Resumo_Projeto.md` atualizados com evidência.
- **Evidência:** commits `eabdcf5` e `46e33fa`, [PR #40](https://github.com/metroisjustabus/ProjectMetroASD/pull/40)

### LOG-019

- **Data:** 2026-11-25
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Arquitetura / Estrutura
- **Tarefa / Módulo:** Reorganizar o repositório por componentes em vez de uma pasta `backend/` única e documentar a estrutura
- **Ferramenta IA:** Claude
- **Prompt / Contexto:**  Resumo: planeamento da estrutura do repo e agente pedido para reorganizar o repositório, com cada ficheiro novo contendo apenas um comentário com o seu propósito, e para documentar a estrutura.
- **Autonomia:** 70%
- **Tempo humano:** 45 min
- **Resultado / Erros:** `backend/` → `services/core/` (módulo Go renomeado) e `frontend/` → `web/`; criados placeholders para `services/ticketing/`, `services/notification/`, `contracts/` (OpenAPI e JSON Schema dos 6 eventos), `deploy/docker-compose.prod.yml` e `deploy/.env.example`; CI, Dockerfile da raiz, `.gitignore`, `.dockerignore` e CODEOWNERS atualizados; criado `docs/architecture.md` com 7 questões em aberto para a equipa (incluindo duas tabelas que não existem no modelo de dados). A imagem continua a ser única (Dockerfile da raiz); a separação das imagens fica para depois. Validação local (2026-11-25, em contentores Docker iguais ao CI): `npm run lint` e `npm run build` passaram; `gofmt` sem problemas nos 17 ficheiros Go dos 3 serviços; `go vet`, `go test` e `go build` de `services/core` passaram; imagem da raiz construída e smoke test OK (`/health`, `/api/hello` e `/` responderam).
- **Evidência:** commit `219e0be`, [PR #41](https://github.com/metroisjustabus/ProjectMetroASD/pull/41)


### LOG-020

- **Data:** 2026-11-30
- **Membro:** João Canais
- **Fase SDLC:** Processo / Git / CI-CD
- **Tarefa / Módulo:** Integrar na `main` todos os ramos de tarefas, sincronizar a `develop` com a `main` e ajustar os workflows ao GitFlow (push primeiro para `develop`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 5 prompts, com a redação revista, em `convo_log_files/2026-11-30/LOG-020-merge-branches-gitflow.md`. Contexto: repositório, `AGENTS.md`, `docs/GITHUB_GUIDELINES.md`, histórico de PRs e CI.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:** Só o commit `219e0be` (reorganização por componentes) faltava na `main` → PR #43, sem conflitos, CI verde. `develop` sincronizada pelo PR #44 (7 conflitos resolvidos com a versão da `main`, após confirmar que nada se perdia) e workflows ajustados pelo PR #45 (CD para dev a partir da `develop`, CI em PRs para `main`, `test-runner` manual). O agente tentou fazer merge do próprio PR #44 e foi bloqueado pelo classificador de permissões (sem revisão humana); o merge foi feito pelo membro. Ficou por corrigir `deploy/docker-compose.local.yml` (caminhos antigos).
- **Evidência:** PR #43 (`866c306`), PR #44 (`28b99b8`), PR #45 (`b589f71`); CI run `46440553179`; `convo_log_files/2026-11-30/LOG-020-merge-branches-gitflow.md`

### LOG-021

- **Data:** 2026-11-30
- **Membro:** João Canais
- **Fase SDLC:** Planeamento
- **Tarefa / Módulo:** Divisão das tarefas 7–34 e da entrega final pelos 5 membros
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 3 prompts, com a redação revista, em `convo_log_files/2026-11-30/LOG-021-task-division.md`. Contexto: issues abertas, `docs/planning/Plano_Tarefas.md`.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:** Issues #16–#39 atribuídas por componente e coluna "Responsável" do plano preenchida; reequilíbrio pedido pelo membro (#25 → João Dias, #35 → Rodrigo). Sem acesso aos campos do GitHub Project (falta o scope `project` no token). Assumido `JLDuni` = João Dias (por confirmar).
- **Evidência:** PR #46; `convo_log_files/2026-11-30/LOG-021-task-division.md`

### LOG-022

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Planeamento / SDD
- **Tarefa / Módulo:** Tarefas 18, 23, 24, 25 e 33 (issues #27, #23, #29, #33, #38): specs 003–007
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 1 prompt, com a redação revista, em `convo_log_files/2026-12-03/LOG-022-ticketing-specs-planning.md`. Contexto: `AGENTS.md`, `docs/requirements.md`, `docs/planning/Dados_Seed.md`, `docs/seed/`, `docs/architecture.md`, `.ai/steering/`, template de spec.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 90 min (estimativa retroativa)
- **Resultado / Erros:** 5 specs criadas com `idea.md` e `plan.md`; o membro aprovou as 19 recomendações (`plan:approved`) e o agente escreveu `requirements.md` (`requirements:draft`). O agente apanhou na própria revisão uma coluna inventada (`is_active` em `ticket_types`) e removeu-a. Inicialmente 19 decisões em aberto (D1–D19) listadas com recomendação para aprovação humana, sem código de produção (`AGENTS.md` §7). Detetadas inconsistências na documentação (`price` vs `price_cents`, `code` em `ticket_types`, idempotência da compra, posse de `trip_occupancy`, formato do JWT) e dependências de tarefas de outros membros (10, 15, 20, 26).
- **Evidência:** commits `9554681` a `e81d08a` (ramo `feature/M3-ticketing-specs`, integrado no ramo da tarefa 22 por `da56d88` e depois apagado a pedido do membro); cada spec ficou no ramo da sua tarefa; `convo_log_files/2026-12-03/LOG-022-ticketing-specs-planning.md`

### LOG-023

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Design / WebApp
- **Tarefa / Módulo:** Guia de design visual comum da web app, a cumprir por todos os membros que fazem páginas (issue #48)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 11 prompts e 1 resposta, com a redação revista, em `convo_log_files/2026-12-03/LOG-023-webapp-design-system.md`. Contexto: `web/src/`, `docs/seed/01-rede-paragens-linhas.md` e `03-tarifario.md`, CSS de gocoimbra.pt (referência visual pedida pelo membro).
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 90 min (estimativa retroativa)
- **Resultado / Erros:** Spec 008 em `plan:draft` com decisões D20–D24 (D21 e D23 atualizadas: amarelo `#FAC85A`, navy `#191428`, Parkinsans) e pré-visualização em `design/index.html` (pasta na raiz, movida de `docs/design/` a pedido do membro) (também em https://claude.ai/artifact/4otfJh6zqSH3mjqLb2aSZs). Quatro iterações; as duas primeiras rejeitadas pelo membro por parecerem genéricas. O logótipo oficial do Metrobus não foi reproduzido (marca de terceiros). A verificação de contraste mostrou que L3 e L4 não podem ter texto branco (2,58:1 e 3,36:1); passam a texto escuro.
- **Evidência:** Issue #48; commits `5ec14af`, `62f97d9` e seguinte; PR #49; `convo_log_files/2026-12-03/LOG-023-webapp-design-system.md`
- **Integração na develop e regra no AGENTS.md (2026-12-07):** a pedido do membro, os 3 commits do design foram aplicados num ramo novo (o ramo do PR #49 vinha de uma `develop` antiga e tinha conflitos), integrado na `develop` pelo PR #64 e o `AGENTS.md` passou a obrigar todas as tarefas de frontend a seguir `design/` (fontes de verdade e regra 9.6). Evidência: commit `d6c9248`; `convo_log_files/2026-12-07/LOG-023-design-main-agents.md`.
- **Tradução para inglês (2026-12-08):** a pedido do membro, `design/index.html` (textos, linhas, bilhetes, estados, `lang="en"`, preços em formato `en-IE`) e `design/README.md` passaram para inglês; os nomes das paragens ficam como no seed. Integrado na `develop` pelo PR do ramo `feature/M3-design-english`; `convo_log_files/2026-12-08/LOG-023-design-english.md`.

### LOG-024

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Backend
- **Tarefa / Módulo:** Tarefa 22 — compra e expiração de bilhetes (issue #23, spec 003)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 1 prompt e 3 respostas, com a redação revista, em `convo_log_files/2026-12-03/LOG-024-ticketing-purchase-impl.md`. Contexto: spec 003 aprovada, `AGENTS.md`, `docs/seed/03-tarifario.md`, `services/core`.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:** Serviço Ticketing com compra idempotente (UNIQUE na mesma transação, 200 replay, 409), carteira, expiração, JWT e `/health`; `go test -race` verde (inclui 20 pedidos concorrentes → 1 bilhete). A falha deliberada mostrou que tirar só a restrição UNIQUE não faz o teste falhar (escritas já serializadas); tirar a pesquisa e a restrição faz. `go mod tidy` escolheu versões que exigem Go 1.25; fixadas versões compatíveis com Go 1.23.
- **Evidência:** commit `161bc13`; PR #50; `convo_log_files/2026-12-03/LOG-024-ticketing-purchase-impl.md`
- **Revisão do PR #50 (2026-12-05):** Comentário do Rafasta236 lido e corrigido: o teste do tipo desconhecido verifica também que `passenger_tickets` fica vazio. `go test -race` verde. Evidência: commit `118d16b`; `convo_log_files/2026-12-05/LOG-024-review-fixes.md`.

### LOG-025

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Backend
- **Tarefa / Módulo:** Tarefa 23 — API de validação idempotente (issue #29, spec 004)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 2 prompts e 3 respostas, com a redação revista, em `convo_log_files/2026-12-03/LOG-025-ticketing-validation-impl.md`. Contexto: spec 004 aprovada, código da tarefa 22, `AGENTS.md` §3–§4.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:** Validação idempotente numa só transação (UNIQUE na chave, DUPLICATE na mesma viagem, REJECTED com motivo) e cliente do Core com timeout, 3 tentativas, backoff e cache. `go test -race` verde (20 pedidos concorrentes → 1 linha e 1 desconto; corrida pela última viagem → 1 aceite). Falha deliberada (desconto fora da transação) fez o teste da corrida falhar em 10 de 10 execuções. Primeira versão da falha deliberada não compilava; refeita. Limitação: numa repetição, `reason` e `remaining_journeys` são recalculados (não guardados, D9).
- **Evidência:** commit `3aa4f78`; PR #51; `convo_log_files/2026-12-03/LOG-025-ticketing-validation-impl.md`
- **Revisão do PR #51 (2026-12-05):** 3 comentários do Rafasta236 corrigidos: chave verificada antes do Core (repetição 200 mesmo com Core 404/em baixo; outra viagem 409); `remaining_journeys_after` guardado para a repetição devolver a resposta original; validade verificada na hora da decisão (D25, proposta a aprovar). 4 testes novos; os da chave e da hora falham com o código anterior. Fica resolvida a limitação de `remaining_journeys` referida acima. Evidência: commit `5c36b3f`; `convo_log_files/2026-12-05/LOG-025-review-fixes.md`.

### LOG-026

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Backend
- **Tarefa / Módulo:** Tarefa 24 — calcular ocupação dinamicamente (issue #33, spec 005)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 2 prompts e 3 respostas, com a redação revista, em `convo_log_files/2026-12-03/LOG-026-ticketing-occupancy-impl.md`. Contexto: spec 005 aprovada, código das tarefas 22 e 23.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:** Ocupação recalculada das validações ACCEPTED dentro da transação da validação, estados LOW/MEDIUM/FULL configuráveis, leitura pública e ajuste STAFF. `go test -race` verde. Erro do agente apanhado pelos testes: recálculo antes de gravar a validação (a nova não contava); corrigido.
- **Evidência:** commit `fa4ff9c`; PR #52; `convo_log_files/2026-12-03/LOG-026-ticketing-occupancy-impl.md`
- **Revisão do PR #52 (2026-12-05):** Comentário do Rafasta236 corrigido: `trip_full` passa a ser guardado em `ticket_validations` e a repetição devolve o valor original. Teste novo nos dois sentidos; `go test -race` verde. Inclui as correções do PR #51 (conflito resolvido à mão). Evidência: commit `d2bd0da`; `convo_log_files/2026-12-05/LOG-026-review-fixes.md`.

### LOG-027

- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Frontend
- **Tarefa / Módulo:** Tarefa 17 — loja e carteira de bilhetes (issue #27, spec 006)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 2 prompts e 3 respostas, com a redação revista, em `convo_log_files/2026-12-03/LOG-027-webapp-ticket-store-impl.md`. Contexto: spec 006 aprovada, contrato `ticketing.yaml` da tarefa 22, `web/`.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 60 min (estimativa retroativa)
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
- **Tempo humano:** 10 min (estimativa retroativa)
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
- **Tempo humano:** 15 min (estimativa retroativa)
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
- **Tempo humano:** 30 min (estimativa retroativa)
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
- **Tempo humano:** 30 min (estimativa retroativa)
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
- **Tempo humano:** 25 min (estimativa retroativa)
- **Resultado / Erros:** Criados `services/core/internal/store/trip.go` e `trip_test.go` (`TripReader`, `MemoryTripStore`, `ErrTripNotFound`), `services/core/internal/api/trips.go`, `router.go` e `trips_test.go` (`GET /health` e endpoint público `GET /api/trips/:tripInstanceId` devolvendo a instância e timeline projetada em UTC conforme `design.md`, `404` quando inexistente, `400` para ID vazio e `500` em falhas de store), e ligado em `services/core/main.go` preservando `/api/hello` e rotas estáticas `TST-05`. `gofmt -l .`, `go vet ./...` e `go test -v -race ./...` em `services/core` passaram sem erros.
- **Evidência:** `services/core/internal/api/trips.go`; `services/core/internal/api/router.go`; `services/core/internal/api/trips_test.go`; `services/core/internal/store/trip.go`; `services/core/internal/store/trip_test.go`; `services/core/main.go`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-033

- **Data:** 2026-12-03 a 2026-12-06
- **Membro:** Sofia Saraiva
- **Fase SDLC:** DevOps / CI
- **Tarefa / Módulo:** Issue #17 (Tarefa 2, NFR8): pôr o CI a verificar todos os serviços Go e tornar o build reproduzível (spec `010-m3-ci-all-services`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: issues atribuídas (#17, #28, #30, #31, #32), AGENTS.md, `docs/requirements.md`, `docs/architecture.md`, `Plano_Tarefas.md`, workflows de CI/CD, Dockerfile. Resumo: o agente analisou as issues e propôs uma ordem de trabalho; para a #17 identificou o que faltava face aos critérios de aceitação, escreveu a spec (aprovada pela humana) e implementou-a.
- **Autonomia:** 70%
- **Tempo humano:** 45 min
- **Resultado / Erros:** Verificado que o trigger de CI para PRs para `main` já tinha sido feito no PR #45 (retirado do âmbito). `services/notification` passou a ter `main.go` mínimo com `GET /health`, teste unitário e Gin no `go.mod`. CI: `quality` dividido em `quality-go` (matriz core/ticketing/notification) e `quality-web`; `tests` passou a matriz com `go test -race` para todos os serviços; `build-and-verify` depende dos três. Dockerfile: `npm install` → `npm ci` com `package-lock.json`. Retrabalho: enquanto o ramo estava por submeter, a `develop` recebeu a implementação do Ticketing (PRs #50–#52), que já tinha `main.go`, testes e passos de CI próprios; o stub `/health` do ticketing foi descartado, os passos de CI do ticketing foram absorvidos pela matriz (mantendo o `-race`), e a spec e o log foram renumerados (003 → 010, LOG-020 → LOG-033) por colisão com números já usados noutros ramos. Verificado pela API do GitHub (2026-12-06) que `develop` e `main` não têm branch protection: exigir os checks antes do merge precisa de um admin. Nota: localmente o gofmt acusa ficheiros por causa de CRLF (`core.autocrlf=true`); no repositório estão em LF e o CI passa.
- **Evidência:** `convo_log_files/2026-12-03/LOG-033-ci-all-services.md`; commit `ceb7298` (local, ainda sem push nem PR)

### LOG-034

- **Data:** 2026-12-06
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Implementação / Mensageria
- **Tarefa / Módulo:** Issue #31 (Tarefa 26, NFR6): configurar RabbitMQ e os eventos assíncronos (spec `011-m3-rabbitmq-events`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: issue #31, AGENTS.md, `docs/requirements.md` §6, `docs/architecture.md`, `Dados_Seed.md` (tabelas 7–12), código do Ticketing (PRs #50–#52). Resumo: o agente escreveu a spec 011 com 4 questões em aberto; a humana decidiu (reescrever o compose local sem esperar pela tarefa 6, publisher no Ticketing sem ligar aos fluxos, payloads confirmados, sem outbox) e aprovou; o agente implementou e validou.
- **Autonomia:** 70%
- **Tempo humano:** 60 min
- **Resultado / Erros:** Contratos JSON Schema (envelope, base comum das perturbações, 6 eventos) e um exemplo por evento, validados com `jsonschema` incluindo 5 casos negativos. Publishers no Core e Ticketing (envelope com UUID v4, mensagem persistente, confirmação do broker, timeout de 2 s, reconexão no publish seguinte) com tipos de payload e teste de contrato contra os exemplos. Consumer no Notification (validação do envelope, topologia `metro.events` → `notification.events` com DLQ, ack manual, reconexão com backoff 1 s→30 s, `/health` com estado do broker). Compose local reescrito (core, ticketing, notification, RabbitMQ) e Dockerfiles do ticketing e notification. Job de CI `integration-broker` e `go vet -tags=integration`. Validação local: `go test -race` (unitários) e testes de integração com RabbitMQ real nos 3 serviços; simulação do job de CI pela porta publicada; stack completa saudável; evento válido consumido, inválido na DLQ; broker parado → serviços continuam a responder e Notification reporta `disconnected`; broker reiniciado → reconexão automática em ~8 s. Erros/retrabalho: a imagem `rabbitmq:3.13-management` (Debian) falha a arrancar nesta máquina (`.erlang.cookie: eacces`), trocada por `rabbitmq:4.1-management`; um ficheiro de teste precisou de `gofmt`; um teste manual pareceu perder a mensagem da DLQ ao reiniciar o broker, mas era porque a mensagem de teste foi enviada sem o flag persistente (confirmado com uma persistente, que sobreviveu). Limitação aceite e documentada: sem outbox, um evento cujo publish falha com o broker em baixo perde-se.
- **Evidência:** `convo_log_files/2026-12-06/LOG-034-rabbitmq-events.md`; commit `1ee3426`; PR #58
- **Revisão do PR #58 (2026-12-08):** ponto 1 da revisão de J0aoCanais corrigido: o Core enviava listas de paragens vazias como `null` (slice nil), que o Notification rejeitava e mandava para a DLQ; `NewEnvelope` passa a enviar `[]`. Teste novo com 8 casos (falha sem a correção); testes do Core verdes. Pontos 2–4 (publicação pelos fluxos, confirmação do AGENTS.md pela equipa, acesso da web ao Notification) ficam para a equipa e para a issue #62. Evidência: commit `45b70ee`.

### LOG-035

- **Data:** 2026-12-06
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Implementação / Backend
- **Tarefa / Módulo:** Issue #30 (Tarefa 27, FR18, FR19): subscrições e preferências de notificação (spec `012-m3-notification-subscriptions`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: issue #30, AGENTS.md, Dados_Seed (tabelas 15 e 16), MI-07, AM-13, código e spec 003 do Ticketing (formato JWT D3, padrão de store e migrações). Resumo: o agente escreveu a spec 012 com 5 questões; a humana decidiu (is_active + removed_at, PUT para alterar, criação idempotente, Web App → Notification por REST, sem verificar ids no Core) e aprovou; o agente implementou e validou.
- **Autonomia:** 75%
- **Tempo humano:** 40 min
- **Resultado / Erros:** Contrato `contracts/openapi/notification.yaml`; base de dados SQLite própria com migração 0001 (`subscriptions` com `is_active`/`removed_at` e índice único parcial; `notification_preferences` com `user_id` único); API `GET/POST /api/subscriptions`, `PUT/DELETE /api/subscriptions/{id}`, `GET/PUT /api/preferences`, só PASSENGER, user id só do JWT; `/health` com verificação da base de dados; função `Preferences.Wants` para a #28. Testes de domínio, store e API (401/403, ciclo completo, privacidade entre passageiros, 15 casos de input inválido, 409, preferências, 20 pedidos concorrentes → uma linha) com `go test -race`. Testes de mutação: retirar o filtro de dono na remoção e retirar o índice único fazem os testes falhar. Execução manual no compose com tokens gerados: todos os fluxos com o código esperado e preferências mantidas após reiniciar o contentor. AGENTS.md §3.2 e `docs/architecture.md` atualizados com a decisão Web App → Notification. Erros/retrabalho: um teste de token expirado dependia do relógio real (corrigido para o relógio do teste); dois ficheiros precisaram de `gofmt`; uma edição automática do compose colocou o volume dentro de `ports` (corrigido à mão). Nota: a chave HS256 deve ter ≥ 32 caracteres fora de testes locais (anotado em `.env.example`).
- **Evidência:** `convo_log_files/2026-12-06/LOG-035-notification-subscriptions.md`; commit `9e312da` (local, ainda sem push nem PR)

### LOG-036

- **Data:** 2026-12-06
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Implementação / Backend
- **Tarefa / Módulo:** Issue #28 (Tarefa 28, FR20, AM-12, AM-15): match de eventos com passageiros afetados e deduplicação (spec `013-m3-notification-matching`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: issue #28, AGENTS.md §4, Dados_Seed (tabela 17 `notifications`), contratos dos eventos (spec 011), store e preferências do Notification (spec 012). Resumo: o agente escreveu a spec 013 com 4 questões; a humana decidiu (tabela `processed_events`; `DisruptionResolved` filtrado pela preferência do tipo original; textos em inglês; FR9 fora até IN-01, com API de leitura incluída) e aprovou; o agente implementou e validou.
- **Autonomia:** 75%
- **Tempo humano:** 40 min
- **Resultado / Erros:** Migração 0002 (`notifications` com `deduplication_key` UNIQUE e CHECKs; `processed_events` com `event_id` como chave primária). Matcher ligado ao consumer: valida o payload, encontra subscritores ativos da linha, paragens, viagem-modelo ou instância, aplica preferências, grava numa só transação o `event_id` e as notificações (`ON CONFLICT DO NOTHING`), entrega (in-app; email simulado por log) e marca `SENT`. Eventos de bilhetes só ficam registados. `GET /api/notifications` (só PASSENGER, só as próprias) e contrato OpenAPI. Testes de domínio, store, matcher e API com `go test -race`: mesmo evento 3 vezes e 20 vezes em concorrência → uma notificação por passageiro; dois eventos da mesma perturbação → uma; payload inválido → nada gravado; preferências e canal respeitados. Teste de integração com RabbitMQ real (mesmo evento publicado duas vezes → uma notificação). Testes de mutação: retirar o UNIQUE da `deduplication_key` ou ignorar as preferências fazem os testes falhar. Execução manual no compose: subscrição, evento publicado duas vezes pela UI de gestão, uma notificação e log "duplicate event ignored". Erros/retrabalho: um teste antigo assumia uma só migração (passou a contar os ficheiros); os testes de integração de pacotes diferentes consumiam a mesma fila em paralelo (CI passa a usar `go test -p 1`); o script de teste manual lia o exemplo em cp1252 e estragou os acentos (corrigido; o serviço guarda UTF-8 corretamente); dois ficheiros precisaram de `gofmt`.
- **Evidência:** `convo_log_files/2026-12-06/LOG-036-notification-matching.md`; commit `cb428c9`; PR #60
- **Revisão do PR #60 (2026-12-08):** ponto 1 da revisão de J0aoCanais corrigido: `stop_ids` e `skipped_stop_ids` a `null` passam a ser lidos como listas vazias (um campo em falta continua rejeitado), para um produtor errado não mandar o evento para a DLQ. Teste novo (falha sem a correção); testes do Notification verdes. Evidência: commit `ce83ec8`.

### LOG-037

- **Data:** 2026-12-06
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Implementação / Backend
- **Tarefa / Módulo:** Issue #32 (Tarefa 29, NFR1, NFR2): tolerância a falhas, retry/fallback e observabilidade no Notification (spec `014-m3-notification-fault-tolerance`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: issue #32, AGENTS.md §3 e §4, requirements (NFR1, NFR2, AM-15, MI-06), código das specs 011 e 013. Resumo: o agente analisou o comportamento atual em falha (qualquer erro ia para a DLQ, entregas falhadas ficavam PENDING para sempre), escreveu a spec 014 com 4 questões; a humana decidiu (retry em processo; 3 colunas novas na tabela 17; `/health` + logs + procedimento em vez de endpoints STAFF; `EMAIL_FAILURE_RATE`) e aprovou; o agente implementou e validou.
- **Autonomia:** 75%
- **Tempo humano:** 40 min
- **Resultado / Erros:** Consumer: erros permanentes (contrato) vão logo para a DLQ; os outros são repetidos após 0,5 s, 2 s e 5 s e só depois vão para a DLQ, com log `ERROR`; ao desligar durante a espera a mensagem volta à fila. Migração 0003 (`delivery_attempts`, `last_delivery_error`, `next_attempt_at`). Pacote `delivery`: envio por canal (in-app; email simulado com `EMAIL_FAILURE_RATE`), registo da falha com backoff (30 s a 10 min), desistência após 5 tentativas, reenvio periódico com reserva atómica (`UPDATE ... RETURNING`) e recuperação de notificações deixadas por um crash. `/health` com `pending_notifications`, `failed_deliveries` e `dlq_messages`; contrato atualizado. Testes unitários e de integração com RabbitMQ (incluindo falha depois do commit → retry → uma só notificação); testes de mutação (retirar a verificação de erro permanente, a reserva ou o limite de tentativas fazem os testes falhar). Simulação com compose dos 5 cenários com resultados em `docs/failure-simulation.md` (Notification em baixo, broker em baixo, falhas de email e reenvio, DLQ e recuperação). Dados_Seed (tabela 17), architecture.md e Plano_Tarefas atualizados. Erros/retrabalho: uma substituição automática alterou o `Scan` errado (corrigido); a imagem `rabbitmq:4.1` sem management falha no arranque nesta máquina (`.erlang.cookie: eacces`), o que parecia um erro de DNS nos testes de integração; os testes passaram a usar o RabbitMQ do compose; dois ficheiros precisaram de `gofmt`.
- **Evidência:** `convo_log_files/2026-12-06/LOG-037-notification-fault-tolerance.md`; commit `ab13016` (local, ainda sem push nem PR)

### LOG-038

- **Data:** 2026-12-05
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Frontend UI
- **Tarefa / Módulo:** T6 da spec `003-m3-live-tracking-ui` (`FR5`, `FR16`, `AM-08`, `MI-09`, `NFR1`, `NFR2`) — Construção da UI de acompanhamento de viagem em tempo real e estado de capacidade em `web/`
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: ficheiros da spec `003-m3-live-tracking-ui` (`idea.md`, `design.md`, `tasks.md`, `requirements.md`, `plan.md`, `.status`) e `AGENTS.md`. Prompt: executar apenas a tarefa T6 sob `implementation:in-progress`, correr testes e linters, atualizar `tasks.md`, atualizar `docs/AI_LOGS.md` e anexar a entrada em `.ai/003-m3-live-tracking-ui/prompt-log.md` sem commitar.
- **Autonomia:** 95%
- **Tempo humano:** 60 min (estimativa retroativa)
- **Resultado / Erros:** Adicionados clientes REST em `web/src/api/core.js` e `web/src/api/ticketing.js` (com timeout estrito de 2s e isolamento de erros para `capacityStatus: "UNAVAILABLE"`), utilitário de formatação UTC→`Europe/Lisbon` em `web/src/utils/time.js`, hook isolado de polling a cada 5s em `web/src/hooks/useTripTracking.js`, componentes `CapacityBadge` e `TripTrackingPage` em `web/src/components/CapacityBadge.jsx` e `web/src/pages/passenger/TripTrackingPage.jsx`, ligação em `web/src/App.jsx` e `web/src/pages/passenger/index.js`, e configuração de testes unitários/UI com `vitest`, `@testing-library/react`, `@testing-library/jest-dom` e `jsdom` (15 testes a passar). Detetado inicialmente erro ESLint `react-hooks/set-state-in-effect` no hook de polling e corrigido removendo `setState` síncrono dentro de `useEffect`. `npm run lint`, `npm test` e `npm run build` em `web/` passaram sem erros nem warnings.
- **Evidência:** `web/src/api/core.js`; `web/src/api/ticketing.js`; `web/src/utils/time.js`; `web/src/hooks/useTripTracking.js`; `web/src/components/CapacityBadge.jsx`; `web/src/pages/passenger/TripTrackingPage.jsx`; `web/src/App.jsx`; `web/src/pages/passenger/TripTrackingPage.test.jsx`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-039

- **Data:** 2026-12-05
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Governance
- **Tarefa / Módulo:** T7 da spec `003-m3-live-tracking-ui` (`FR5`, `FR16`, `NFR8`) — Verificação final de testes e linters, validação do registo de prompts (T1–T7) e fecho da fase de implementação
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: ficheiros da spec `003-m3-live-tracking-ui` (`idea.md`, `design.md`, `tasks.md`, `requirements.md`, `plan.md`, `.status`) e `AGENTS.md`. Prompt: executar apenas a tarefa final T7 sob `implementation:in-progress`, correr todos os testes e linters relevantes nos serviços/UI afetados, marcar T7 em `tasks.md`, atualizar `.status` para o estado concluído/revisão de `AGENTS.md`, atualizar `docs/AI_LOGS.md` e anexar a entrada T7 no final de `.ai/003-m3-live-tracking-ui/prompt-log.md` sem alterar entradas anteriores nem commitar.
- **Autonomia:** 95%
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** Verificação completa sem erros nos módulos afetados: em `services/core` e `services/ticketing`, `gofmt -l .` limpo, `go vet ./...`, `go test -count=1 -race ./...` e `go build ./...` passaram (todos os pacotes com testes passaram); em `services/notification` (placeholder não afetado pela spec 003), `gofmt -l .` e `go vet ./...` passaram, enquanto `go build ./...` falha apenas por ausência da função `main` no placeholder. Em `web/`, `npm run lint`, `npm test` (3 ficheiros, 15 testes) e `npm run build` passaram. Confirmadas as entradas T1–T6 em `.ai/003-m3-live-tracking-ui/prompt-log.md` e anexada T7; T7 marcada em `tasks.md`; `.status` atualizado para `implementation:done` conforme `AGENTS.md`.
- **Evidência:** `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`; `.ai/sdd/specs/003-m3-live-tracking-ui/.status`; `.ai/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-040

- **Data:** 2026-12-07
- **Membro:** JLDuni
- **Fase SDLC:** Frontend / Design System
- **Tarefa / Módulo:** T8 da spec `003-m3-live-tracking-ui` (`FR5`, `FR16`, `AGENTS.md §9.6`) — Alinhamento visual da UI de acompanhamento em tempo real com `design/README.md` e `design/index.html`
- **Ferramenta IA:** Antigravity (Gemini)
- **Prompt / Contexto:** Contexto: `design/README.md`, `design/index.html`, `AGENTS.md §9.6`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md` e `web/`. Prompt: executar a tarefa T8 de `tasks.md` e correr os testes e linters.
- **Autonomia:** 95%
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** Fonte `Parkinsans` adicionada em `web/index.html`; tokens visuais aprovados (`#FAC85A`, `#191428`, `#F7F6F2`, `#FFFFFF`, `#625D72`, `#E6E3EC`, estados `#137A43`/`#9A5700`/`#B3261E`, e `#1F5FAD`/`#D7262E`/`#5FA334`/`#8C8C8C` apenas nos símbolos de linha `L1`–`L4`) aplicados em `web/src/App.css`, `web/src/App.jsx`, `web/src/components/CapacityBadge.jsx` e `web/src/pages/passenger/TripTrackingPage.jsx`, preservando as abas/rotas existentes (`Início`, `Bilhetes`, `Carteira` e `/trips/:id`) e todas as asserções Vitest; adicionados testes em `App.test.jsx` e `CapacityBadge.test.jsx`. `npm run lint`, `npm test` (9 ficheiros, 40 testes) e `npm run build` em `web/`, bem como `gofmt -l .`, `go vet ./...` e `go test -count=1 -race ./...` em `services/core` e `services/ticketing`, passaram sem erros.
- **Evidência:** `web/index.html`; `web/src/App.css`; `web/src/App.jsx`; `web/src/App.test.jsx`; `web/src/components/CapacityBadge.jsx`; `web/src/components/CapacityBadge.test.jsx`; `web/src/pages/passenger/TripTrackingPage.jsx`; `.ai/sdd/specs/003-m3-live-tracking-ui/prompt-log.md`; commit pendente

### LOG-041

- **Data:** 2026-12-08
- **Membro:** JLDuni
- **Fase SDLC:** Revisão / Integração
- **Tarefa / Módulo:** PR #63 — Live Trip Tracking (FR5, FR16)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Corrigir o arranque sem seed, alinhar os contratos e reutilizar a ocupação da spec 005. Verificar os serviços e o browser.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** O Core serviu a viagem L3 com nove paragens e devolveu 404 para um UUID desconhecido. Os dois endpoints Ticketing devolveram o formato canónico. Chromium manteve o itinerário visível depois de parar Ticketing. Passaram testes Go com race, vet, 40 testes WebApp, lint, build e verificações YAML. A sandbox inicial bloqueava sockets locais. A verificação passou com acesso a loopback. A integração SQLite fica dependente do PR #56 e dos horários por paragem.
- **Evidência:** PR #63; [verificação HTTP e Chromium](../.ai/sdd/specs/003-m3-live-tracking-ui/implementation_summary_003_m3_live_tracking_ui.md#pr-63-review-verification); [prompt integral](../.ai/sdd/specs/003-m3-live-tracking-ui/prompt-log.md).

### LOG-042

- **Data:** 2026-12-08
- **Membro:** JLDuni
- **Fase SDLC:** Integração / Git
- **Tarefa / Módulo:** Resolução de conflitos e verificação do PR #63 (FR5, FR16)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Resolver a integração de `origin/develop` (`388cea1`) em `feature/create-live-tracking-UI` e verificar serviços e WebApp.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 15 min (estimativa retroativa)
- **Resultado / Erros:** O único ficheiro em conflito foi este registo. Foram mantidos os IDs de develop e renumerados os quatro registos de tracking com IDs duplicados (LOG-033–036 → LOG-038–041). O Core arrancou com um único handler de detalhe, devolveu 200 com nove paragens para a viagem L3 de demonstração e 404 para um UUID desconhecido. Passaram `go test -race ./...` nos três serviços, 40 testes WebApp com a opção de compatibilidade do Node 26, lint e build.
- **Evidência:** PR #63; [registo da integração](../.ai/sdd/specs/003-m3-live-tracking-ui/prompt-log.md).




### LOG-043


- **Data:** 2026-12-03
- **Membro:** João Canais
- **Fase SDLC:** Medição / Análise crítica
- **Tarefa / Módulo:** Tarefa 32 — analisar métricas de utilização de IA (issue #38, spec 007)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 2 prompts e 3 respostas, com a redação revista, em `convo_log_files/2026-12-03/LOG-028-ai-metrics-analysis.md`. Contexto: spec 007 aprovada, `docs/AI_LOGS.md`, `gh`.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** Script reproduzível (bash/awk/git/gh) que gera as lacunas e as métricas; rascunho da análise crítica. Detetou que LOG-003/004/005 referem commits inexistentes (excluídos, D18) e 8 registos com campos por preencher. Um número do rascunho estava errado (26 em vez de 21 commits), apanhado pela verificação automática. T1 (perguntar aos autores) e T4 (revisão) ficam para o membro.
- **Evidência:** commit `0890d82`; PR #54; `convo_log_files/2026-12-03/LOG-028-ai-metrics-analysis.md`


### LOG-044

- **Data** — 2026-12-08
- **Membro** — Rafael Gomes
- **Fase SDLC** — DevOps, implementação e testes
- **Tarefa** — Ligar o deploy de Dev à publicação da imagem validada pelo CI ([issue #12](https://github.com/metroisjustabus/ProjectMetroASD/issues/12), NFR5, NFR7, NFR8).
- **Ferramenta de IA** — ChatGPT Work / Codex
- **Contexto** — Rafael pediu uma explicação sobre o paralelismo entre o CI e o CD. Após rever a sequência proposta, autorizou a alteração numa branch para posterior PR a `develop`.
- **Autonomia e tempo humano** — 60% de autonomia e 15 min de trabalho humano para esta implementação (estimativas de Rafael). O planeamento anterior foi estimado por Rafael em 60% de autonomia e 90 minutos de trabalho humano.
- **Resultado** — O CI publica por SHA a imagem que passou o smoke test. O CD é chamado depois da publicação em `develop` e aguarda pelo health check. `actionlint`, os cenários simulados e a resolução da imagem no Compose passaram. A execução integrada no GHCR e na VM fica para depois do merge.
- **Evidência** — [Spec 015 e resultados locais](../.ai/sdd/specs/015-dev-cicd/tasks.md).

### LOG-045

- **Data:** 2026-12-07
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Frontend
- **Tarefa / Módulo:** Tarefa 18, T2 — acesso Staff (FR14, FR15, S18-01)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Implementar apenas T2 da spec aprovada, testar acesso Staff e respostas 401/403 e redigir a mensagem de commit no chat.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 25 min (estimativa retroativa)
- **Resultado / Erros:** Link Staff e acesso direto por fragmento com verificação da sessão. O conteúdo protegido é removido após perda de acesso. Passaram 32 testes WebApp, lint, build e testes da API Ticketing. No Node 26, o primeiro teste falhou por incompatibilidade de Web Storage com jsdom. A execução passou com `NODE_OPTIONS=--no-experimental-webstorage`.
- **Evidência:** [Verificação T2](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md#t2-verification-s18-01-s18-07), [prompt log da Tarefa 18, entrada 6](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md).

### LOG-046

- **Data:** 2026-12-07
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Frontend
- **Tarefa / Módulo:** Tarefa 18, T3 — inspeção de bilhetes (FR14, S18-02/03/05)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Implementar apenas T3 da spec aprovada, verificar filtros e histórico, actualizar os registos e redigir a mensagem de commit no chat.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 40 min (estimativa retroativa)
- **Resultado / Erros:** Pesquisa Staff por bilhete ou viagem, histórico e validações aceites, cancelamento de pedidos obsoletos. A primeira execução revelou que o jsdom não fornece `AbortSignal.any`. A propagação do cancelamento passou a usar eventos de `AbortSignal`. Passaram 38 testes WebApp com a opção de compatibilidade do Node 26, lint e build.
- **Evidência:** [Verificação T3](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md#t3-verification-fr14-s18-020305), [prompt log da Tarefa 18, entrada 7](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md).

### LOG-047

- **Data:** 2026-12-08
- **Membro:** JLDuni
- **Fase SDLC:** Integração / Git
- **Tarefa / Módulo:** Resolução de conflitos de Staff e tracking (FR5, FR14–FR16)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Resolver os conflitos da integração de `origin/develop` (`263bf39`) no ramo Staff.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** Preservados o acompanhamento de viagens, a navegação e a proteção Staff e os registos dos dois ramos. Os três IDs Staff sobrepostos passaram de LOG-028–030 para LOG-043–045. Passaram 55 testes WebApp (com a opção de compatibilidade de armazenamento do Node 26), lint, build e os testes Go com race nos três serviços.
- **Evidência:** [Registo da integração](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md); teste de navegação em `web/src/App.test.jsx`.

### LOG-048

- **Data:** 2026-12-08
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Frontend
- **Tarefa / Módulo:** Tarefa 18, T4 — ocupação da viagem (FR15, S18-04/06)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Implementar apenas T4 e verificar a seleção, atualização e cancelamento da leitura de ocupação.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** Painel Staff com leitura partilhada pelo cliente Ticketing, atualização a cada cinco segundos e distinção entre zero observado e ausência de observação. Passaram 62 testes WebApp (com a opção de armazenamento para Node 26), lint e build. Os sete casos novos usaram respostas simuladas.
- **Evidência:** [Verificação T4](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md#t4-verification-fr15-s18-0406), [prompt log, entrada 9](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md).

### LOG-049

- **Data:** 2026-12-08
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Frontend
- **Tarefa / Módulo:** Tarefa 18, T5 — resiliência e apresentação (FR14, FR15, S18-05/07/08)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Executar apenas T5 e verificar respostas fora de ordem, falhas isoladas, recuperação, acesso e apresentação da interface Staff.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** Cinco testes novos passaram. Total de 67 testes WebApp, lint e build verdes. Chromium verificou teclado, texto inglês, hora de Lisboa e ausência de deslocamento horizontal a 1280, 375 e 320 px. O guião de browser precisou de activar o domínio Page e distinguir a largura da janela da área útil com scrollbar. Os testes usaram respostas simuladas.
- **Evidência:** [Verificação T5](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md#t5-verification-fr14-fr15-s18-050708), [prompt log, entrada 10](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md).

### LOG-050

- **Data:** 2026-12-08
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Integração
- **Tarefa / Módulo:** Tarefa 18, T6 — verificação final (FR14, FR15, NFR1, NFR8)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Executar apenas T6, verificar Staff e passageiro com serviços locais, registar a evidência e redigir a mensagem de commit.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** Passaram 67 testes WebApp, lint e build. Core e Ticketing locais confirmaram consulta Staff 200, consulta do passageiro 403 e ocupação 1/80. Chromium verificou navegação e acesso direto, histórico e ocupação, e a manutenção do itinerário quando Ticketing parou. Confirmada issue #25. T6 concluída com estado `implementation:done`.
- **Evidência:** [Verificação T6](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md#t6-verification-fr14-fr15-nfr1-nfr8); [prompt log, entrada 11](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md); [issue #25](https://github.com/metroisjustabus/ProjectMetroASD/issues/25).

### LOG-051

- **Data:** 2026-12-07
- **Membro:** JLDuni
- **Fase SDLC:** SDD / Verificação
- **Tarefa / Módulo:** Tarefa 18, T1 — integração Staff (FR14, FR15)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Registar as aprovações humanas das quatro fases e as decisões de interface. Verificar os contratos, pontos de integração WebApp e respostas de referência com base na revisão T1 anterior.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 10 min (estimativa retroativa)
- **Resultado / Erros:** T1 concluída e estado `implementation:in-progress`. Contratos e exemplos verificados em `dd80236`. Testes `go test ./internal/api ./internal/store` passaram. A navegação e o acesso direto ficam para T2.
- **Evidência:** [Checklist e verificação T1](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/tasks.md#t1-verification-fr14-fr15), [prompt log da Tarefa 18, entrada 5](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md).

### LOG-052

- **Data:** 2026-12-08
- **Membro:** JLDuni
- **Fase SDLC:** Integração / Git
- **Tarefa / Módulo:** Resolução de conflitos entre registos Staff (FR14, FR15) e métricas de IA
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Resolver os conflitos da integração de `origin/develop` (`727b21c`) no ramo Staff.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 15 min (estimativa retroativa)
- **Resultado / Erros:** Preservados ambos os registos que usavam LOG-043. O registo Staff T1 passou a LOG-051 e a ligação do registo de métricas passou a apontar para LOG-043. Verificada a correspondência entre os IDs do resumo e os detalhes.
- **Evidência:** [Registo da integração](../.ai/sdd/specs/016-m3-staff-inspection-occupancy/prompt-log.md).

### LOG-055

- **Data** — 2026-12-04
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento, implementação e testes
- **Tarefa / Módulo** — Issue #20, login e registo na WebApp, spec 010
- **Ferramenta IA** — ChatGPT Work / Codex
- **Prompt / Contexto** — Preparar a spec da autenticação, incluir proteção CSRF e validar a integração com o Core e o Ticketing. Rafael aprovou as fases SDD e autorizou a implementação.
- **Autonomia** — 85% (estimativa de Rafael)
- **Tempo humano** — 60 min (estimativa de Rafael)
- **Resultado / Erros** — Implementados registo, login, logout, sessões e encaminhamento para o Ticketing. O teste de CSRF levou a corrigir a ordem da validação e do limite de pedidos. Os testes locais e o ensaio HTTPS passaram. Num navegador real passaram o registo, o login de passageiro e staff, a persistência da sessão e o logout. A integração da interface com o #53, o PR e o CI estão pendentes.
- **Evidência** — [Issue #20](https://github.com/metroisjustabus/ProjectMetroASD/issues/20) e [registo local](../convo_log_files/2026-12-04/LOG-055-authentication-planning.md).
- **Integração de 8 de dezembro** — A cópia local integra a sessão com a loja e carteira do #53. Passaram 28 testes, lint e build da WebApp, vet, testes com deteção de corridas e compilações do Core e Ticketing. O percurso de conta e compra passou no Chromium com HTTPS. A publicação e o CI aguardam o #56.
- **Ajuste visual** — A navegação, os formulários e a interface de bilhetes foram alinhados com o design inglês do [#65](https://github.com/metroisjustabus/ProjectMetroASD/pull/65). Passaram os 28 testes e o ensaio no Chromium a 1280 e 390 px.

### LOG-056

- **Data** — 2026-12-07
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento, SDD, implementação e testes
- **Tarefa / Módulo** — Consulta pública da rede na WebApp, FR2–FR4
- **Ferramenta IA** — ChatGPT Work / Codex
- **Prompt / Contexto** — Preparar a #16 e identificar as decisões necessárias para consultar horários por paragem.
- **Autonomia e tempo humano** — 80% de autonomia e 40 min de trabalho humano (estimativas de Rafael).
- **Resultado / Erros** — Rafael aprovou plano, requisitos, desenho e tarefas. Ao testar a primeira versão, pediu a pesquisa direta por paragem como entrada principal e a manutenção da vista Linhas. A página Rede mostra os percursos diretos e os horários planeados do dia selecionado, com identificação dos dados de demonstração. Passaram a validação do OpenAPI, vet, testes do Core e de Ticketing, lint, 29 testes e build da WebApp e o ensaio WebApp + Core a 1440, 390 e 320 px. A spec está em `implementation:in-progress`, com validação dos valores de demonstração, PR e CI pendentes.
- **Evidência** — [Issue #16](https://github.com/metroisjustabus/ProjectMetroASD/issues/16), [Registo](../convo_log_files/2026-12-07/LOG-056-webapp-network-consultation-planning.md).
- **Integração de 8 de dezembro** — A página Network foi alinhada com a navegação inglesa da #20 e com o guia do #65. A pré-visualização conjunta permite a consulta pública e mantém a autenticação e a compra disponíveis. Passaram 33 testes da WebApp, lint, build, testes do Core com deteção de corridas e o percurso HTTPS em desktop e telemóvel.
- **Revisão visual** — A página passou a abrir a primeira paragem do catálogo e a apresentar pesquisa lateral, lista com seleção visível e horário expansível. Passaram 34 testes da WebApp, lint e build.
- **Ensaio de integração** — O ensaio em Chromium a 390 e 1280 px confirmou consulta pública com horários do Core, mudança de dia, dados de demonstração assinalados e correspondências entre linhas, com Ticketing e Notification parados. Passaram o lint, os 73 testes e o build da WebApp, vet e os testes do Core com deteção de corridas. Na base final com os PRs #72 e #73, também passaram os 77 testes da WebApp, o lint, o build, o vet e os testes do Core com deteção de corridas.

### LOG-053

- **Data** — 2026-12-04 a 2026-12-08
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento, implementação e testes
- **Tarefa / Módulo** — Issue #24, API de leitura da rede no Core, spec 009
- **Ferramenta IA** — ChatGPT Work / Codex
- **Prompt / Contexto** — Preparar a spec da API da rede, alinhar o contrato de consulta de viagens com o PR #51 e implementar as tarefas após aprovação humana.
- **Autonomia** — 80% (estimativa do revisor humano)
- **Tempo humano** — 45–60 min (estimativa)
- **Resultado / Erros** — Rafael reviu o contrato e as alterações antes de publicar a branch. Implementadas seis rotas públicas com SQLite, migrações, seed e OpenAPI. Testes do Core e integração local com Ticketing passaram. O teste de seed detetou e permitiu corrigir o horário inicial de sábado da L1.
- **Evidência** — [Issue #24](https://github.com/metroisjustabus/ProjectMetroASD/issues/24), [commit `1364ce8`](https://github.com/metroisjustabus/ProjectMetroASD/commit/1364ce80d09b1368ae71386c1dc2edf2b64b041d) e [registo local](../convo_log_files/2026-12-04/LOG-053-core-network-read-planning.md). [PR #56](https://github.com/metroisjustabus/ProjectMetroASD/pull/56) aberto para `develop`. Os três checks passaram no [CI em `87bd136`](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/47381973678).
- **Revisão do PR #56** — A pedido de Rafael após a revisão de Sofia, a listagem de viagens inclui o template e a hora planeada de partida. O teste detetou os campos ausentes antes da correção. Passaram a verificação do OpenAPI, vet, build e testes do Core e Ticketing. A rota de detalhe foi alinhada durante a integração abaixo. [Comentário da revisão](https://github.com/metroisjustabus/ProjectMetroASD/pull/56#issuecomment-7519611365)
- **Integração com `develop`** — Em 2026-12-08, foram resolvidos os conflitos no índice de IA e no `go.sum` do Core sobre a base anterior `388cea1`. Nessa base passaram o vet, os testes com deteção de corridas e os builds dos três serviços, os 24 testes da WebApp e o ensaio HTTP do Core. [CI do commit de correção](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48083900115)
- **Merge do #63** — A `develop` avançou para `263bf39`. Rafael aprovou uma única rota de detalhe com existência confirmada em SQLite. A viagem de demonstração mantém as nove paragens quando consta da base. As restantes viagens sem horários devolvem `stops: []`. O ensaio Core–Ticketing confirmou 201 para viagem persistida e 422 para ID desconhecido. Passaram os testes com deteção de corridas nos três serviços e os 40 testes da WebApp. [PR #63](https://github.com/metroisjustabus/ProjectMetroASD/pull/63)

### LOG-054

- **Data** — 2026-12-05
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento, implementação e testes
- **Tarefa / Módulo** — Issue #26, recálculo de chegadas por atraso no Core, spec 011
- **Ferramenta IA** — ChatGPT Work / Codex
- **Prompt / Contexto** — Preparar a spec para recalcular chegadas das paragens restantes de uma viagem. Rafael aprovou as fases SDD e autorizou a implementação.
- **Autonomia** — 80% (estimativa de Rafael)
- **Tempo humano** — 80 min (estimativa de Rafael)
- **Resultado / Erros** — Implementados a migração de horários, o recálculo transacional e a rota pública. Os testes confirmaram a repetição do atraso, a preservação das viagens existentes, a rejeição de horários fora de ordem e o rollback em caso de falha. A validação visual com a #21, o PR e o CI ficam pendentes.
- **Evidência** — [Issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26) e [registo local](../convo_log_files/2026-12-05/LOG-054-trip-delay-planning.md).

- **Integração de 8 de dezembro** — Integrada a #26 localmente sobre `5728206`. O Chromium apresentou o atraso de seis minutos sem recarregar em cerca de 5,4 segundos e manteve o detalhe disponível quando a ocupação falhou. Passaram os testes com deteção de corridas dos três serviços e os 40 testes da WebApp. O registo detalhado distingue esta validação dos testes das branches locais de autenticação, rede e ocorrências.

### LOG-057

- **Data** — 2026-12-05
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento, implementação e testes
- **Tarefa / Módulo** — Issue #22, cancelamentos e desvios no Core, spec 012
- **Ferramenta IA** — ChatGPT Work / Codex
- **Prompt / Contexto** — Preparar a spec para ocorrências por viagem e distinguir resolução de retoma. Rafael aprovou as fases SDD e autorizou o avanço.
- **Autonomia** — 75% (estimativa de Rafael)
- **Tempo humano** — 60 min (estimativa de Rafael)
- **Resultado / Erros** — O checkout de integração reúne o Core do #56, a autenticação e os horários. Passaram os testes de migração, autorização, cancelamento, desvio, resolução e retoma, incluindo rollback e concorrência. A validação visual e os eventos estão pendentes.
- **Evidência** — [Issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22) e [registo local](../convo_log_files/2026-12-05/LOG-057-trip-disruptions-planning.md).
- **Ensaio de integração** — A projeção utilizada pelo tracking passou a ler a ocorrência operacional na mesma consulta de SQLite. Em Chromium, um cancelamento parcial manteve as duas primeiras paragens, a resolução manteve o cancelamento e a retoma atualizou as duas últimas estimativas para 08:26/08:36. O desvio indicou a linha de destino, omitiu a paragem escolhida e preservou o histórico. Passaram os testes do Core com deteção de corridas, lint, os 71 testes e o build da WebApp.

### LOG-058

- **Data** — 2026-12-08
- **Membro** — Rafael Gomes
- **Fase SDLC** — Implementação e testes
- **Tarefa** — Seleção de partidas pela origem, destino e data no Live Tracking ([issue #21](https://github.com/metroisjustabus/ProjectMetroASD/issues/21), FR5).
- **Ferramenta de IA** — ChatGPT Work / Codex
- **Contexto** — O passageiro deve indicar os nomes das paragens e a data. A linha pode ser apresentada no resultado.
- **Autonomia e tempo humano** — 80% de autonomia e 30 min de trabalho humano (estimativas de Rafael).
- **Resultado** — O Core filtra as partidas cuja viagem passa depois pelo destino. A WebApp mostra a hora na paragem de origem e mantém origem, destino e data ao voltar do detalhe.
- **Evidência** — Passaram lint, build e 78 testes da WebApp. Em Chromium, Casa do Sal → Açude mostrou a partida às 08:02 e abriu a viagem esperada. O sentido inverso na demonstração devolveu uma lista vazia. Na integração com o #74, o tracking mostrou cancelamento, retoma com mais seis minutos e desvio, e preservou a lista de paragens quando a ocupação ficou indisponível. [Registo da sessão](../convo_log_files/2026-12-08/LOG-058-live-tracking-origem-destino.md) e [validação técnica](../.ai/sdd/specs/003-m3-live-tracking-ui/prompt-log.md).
- **Preparação para integração** — Atualizada a branch com a `develop` após a integração dos PRs #74 e #75. O conflito no índice de IA ficou resolvido mantendo os registos LOG-057 e LOG-058.

### LOG-059

- **Data:** 2026-12-08
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Frontend / DevOps
- **Tarefa / Módulo:** HTTPS para o login no Docker e na VM de dev; barra de navegação, hero, rodapé e cartões de bilhete segundo `design/` (spec 017, FR1, FR5, FR10, NFR6)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 3 prompts, com a redação revista, em `convo_log_files/2026-12-08/LOG-059-webapp-shell-https.md`. Contexto: `design/`, `docs/authentication.md`, compose de `deploy/`, `web/src/`, issues atribuídas.
- **Autonomia:** 80% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 30 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Proxy Caddy com CA interna nas stacks local e dev; fluxo de registo, login, compra idempotente e carteira verificado em `https://localhost:8443`. Estrutura da WebApp segundo o design, sem tocar nas partes do #16, #22 e #62. Quatro erros de CSS detetados nas capturas e corrigidos; os testes `curl` falharam primeiro por erros do próprio script (expansão de chavetas, limite de registos).
- **Evidência:** spec `.ai/sdd/specs/017-webapp-shell-https/`; ramo `feature/M3-webapp-shell-https`, commit `80c700d`, PR #77 para `develop`; `convo_log_files/2026-12-08/LOG-059-webapp-shell-https.md`
- **Seguimento (2026-12-08):** o membro pediu as páginas Lines e Map do design, menu conforme o papel (Tickets, Wallet e Buy ticket só para passageiro com sessão; Staff só para Staff) e o merge do PR #76. Spec 017 atualizada (SH-09 a SH-12) e aprovada pelo membro, sem minutos por paragem por não existirem na API. Feito o merge dos PRs #74, #75 e #76 a pedido do membro. Erros encontrados: conflito de nomes "Lines" com o botão da página Network (teste ajustado) e regra do corredor presa a linhas com mais de 20 paragens (passou a depender dos dados).
- **Seguimento 2 (2026-12-08):** Home mais rica a pedido do membro (estado das linhas, linhas num relance, como funciona, tarifas, todas escolhidas por ele) e pesquisa no formato do planeador do design (From ⇅ To, Date + Search, sem hora). Erro encontrado nas capturas: os nomes acessíveis dos campos incluíam as opções do `<select>`; corrigido.

### LOG-060

- **Data:** 2026-12-08
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Backend / DevOps
- **Tarefa / Módulo:** `stop_schedules` de todas as viagens a partir dos minutos do `docs/seed/01`; `deploy/seed-demo.py` com os cenários do `docs/seed/02`, a ocupação do `docs/seed/04` e um passageiro com bilhetes; rota pública de ocupação no Caddy (spec 018)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** 1 prompt e 3 decisões do membro, com a redação revista, em `convo_log_files/2026-12-08/LOG-060-demo-seed.md`. Contexto: `docs/seed/`, `services/core/internal/store/`, APIs de perturbações e de ocupação, specs 009, 011 e 013.
- **Autonomia:** 85% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 20 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Pesquisa direta, horários por paragem e acompanhamento com dados reais (ex.: Coimbra-B → Serpins com 33 partidas num dia útil). Script corrido 5 vezes com o mesmo resultado (carteira com 4 bilhetes). Erros: o desvio exige as paragens omitidas (passou a enviar as da L2 que a L1 não serve); a segunda execução bateu no limite de registos por IP (passou a entrar primeiro e só registar se a conta não existir); a ocupação aparecia "Unavailable" em HTTPS porque o Caddy não encaminhava `/ticketing` (rota só para a leitura pública). O atraso L1 08:30 ficou de fora: não há endpoint de atraso (spec 011 / #26).
- **Evidência:** spec `.ai/sdd/specs/018-demo-seed/`; ramo `feature/M3-demo-seed`, commits `25b2fe7`, `55ab846` e `250d03a`, PR #79 para `develop`; testes Go do Core (incluindo `stop_schedule_seed_test.go`); `convo_log_files/2026-12-08/LOG-060-demo-seed.md`
- **Seguimento (2026-12-08):** o membro pediu que o cartão "Where are you going today?" mostrasse logo resultados. Passou a abrir em Coimbra-B → Lousã - Estação como no design, com as próximas partidas (partida → chegada, terminal, duração e estado). Se já não houver viagens hoje, mostra as do dia seguinte. Spec 017 SH-15. Erro apanhado pelos testes: o botão "See tomorrow" passava o evento do clique como argumento.
- **Seguimento 2 (2026-12-08):** a pedido do membro, o planeador ganhou o filtro "Leave at" do design, ao lado da data (spec 017 SH-16), revertendo a decisão anterior de mostrar só o dia. O campo vem preenchido com a hora atual de Lisboa, para a pesquisa mostrar primeiro as partidas mais próximas.
- **Seguimento 3 (2026-12-08):** o link "Staff inspection" no menu aparecia como um botão branco sem texto legível (estilo antigo `.app .staff-link` com prioridade sobre o menu); passou a usar o estilo dos outros itens do menu.

### LOG-061

- **Data** — 2026-12-09
- **Membro** — Rafael Gomes
- **Fase SDLC** — Implementação e testes
- **Tarefa** — Correção do planeador para distinguir percursos indisponíveis num desvio ou cancelamento (FR7, FR8, AM-11), PR #79.
- **Ferramenta IA** — ChatGPT Work / Codex
- **Prompt / Contexto** — Corrigir a pesquisa que apresentava a viagem das 17:00 da L2 entre República e Serpins mesmo quando a origem estava omitida pelo desvio. Manter acessível a consulta da ocorrência.
- **Autonomia:** Por confirmar pelo membro.
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros** — O planeador verifica as ocorrências da origem e do destino, sinaliza o percurso indisponível e permite abrir o acompanhamento. Uma viagem desviada ou parcialmente cancelada continua disponível quando ambas as paragens selecionadas são servidas. Foi estabilizado o teste de inversão de origem e destino, que dependia da hora real.
- **Evidência** — Passaram o lint, 109 testes e build da WebApp, incluindo os sete novos cenários de regressão. Passaram também `go vet` e `go test` no Core após incluir os contratos no contentor de testes. Em Chromium, o desvio da L2 às 17:00 mostra a origem omitida em República → Serpins e mantém a duração de 69 minutos entre Aeminium e Serpins. [Issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22), [PR #79](https://github.com/metroisjustabus/ProjectMetroASD/pull/79).



### LOG-062

- **Data:** 2026-12-08
- **Membro:** Rodrigo Rodrigues
- **Fase SDLC:** Implementação / Infra
- **Tarefa / Módulo:** Tarefa 5 — Dockerfiles independentes por serviço (spec 009, Issue #5)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: spec 009 aprovada (`tasks:approved`), `AGENTS.md`,
  `docs/architecture.md`, `.ai/steering/tech-stack.md`, código atual de
  `services/core/main.go`, `services/ticketing/main.go`, `services/notification/main.go`
  (stub de 4 linhas), `web/package.json`, `web/nginx.conf` (placeholder). Resumo: preencher
  os quatro Dockerfiles já versionados mas vazios, escrever `web/nginx.conf`, adicionar
  `.dockerignore`s e validar localmente. Sessão completa em
  `convo_log_files/2026-12-08/LOG-028-independent-dockerfiles.md`.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 60 min (estimativa retroativa)
- **Resultado / Erros:**
  - **Escritos:** `services/core/Dockerfile`, `services/ticketing/Dockerfile`,
    `services/notification/Dockerfile` (build deferido, D4 — `main.go` é stub de 4 linhas
    sem `func main`), `web/Dockerfile`, `web/nginx.conf` (substituído o placeholder),
    `.dockerignore` em `services/core/`, `services/ticketing/`, `services/notification/`,
    `web/`. Spec 009 ajustada durante a implementação (portas `5000`/`5001` do código em vez
    de `8080` do draft inicial; Ticketing passa a ser construído, Notification continua
    deferido; `web/nginx.conf` deixa de ser cópia para `conf.d/default.conf` e passa a ser
    config principal em `/etc/nginx/nginx.conf`).
  - **Correções durante a validação:**
    - Draft inicial da spec usava `8080`; `services/core/main.go` usa `PORT` com default
      `5000` e `services/ticketing/main.go` usa `PORT` com default `5001`. Spec atualizada
      antes da implementação (D5).
    - `web/nginx.conf` na primeira versão colocou `pid /run/nginx.pid` em
      `conf.d/default.conf` → `[emerg] "pid" directive is not allowed here`. Corrigido:
      ficheiro reescrito como config principal, `pid /tmp/nginx.pid`, `listen 8080`.
    - `USER nginx` + `listen 80` = `bind() ... (13: Permission denied)` — antecipado e
      evitado mudando a porta interna para `8080`.
    - `metro-web` `docker history | grep KEY` deu **falso positivo**: as entradas
      correspondem ao `nginx_signing.rsa.pub` (chave pública) e a `--build-deps` do próprio
      build script do `nginx:alpine`, não a segredos nossos. Confirmado com
      `docker run --rm metro-web sh -c 'env | grep ...'` → `no env secrets (expected)` e
      `docker history | grep -v 'nginx_signing\|KEY_SHA512\|\.build-deps'` → `no matches
      in our layers (expected)`. O comando T5b em `tasks.md` foi ajustado para incluir o
      filtro das camadas da imagem base do nginx.
  - **Validação local (2026-12-08):**
    - **T1 Core:** `docker build` OK; `docker run -p 5000:5000`; `curl /health` →
      `{"status":"ok"}` (NFR7); `curl /api/hello` → `{"message":"Hello from MetroIsJustABus
      backend"}`.
    - **T2 Web:** `docker build` OK; `docker run -p 8081:8080`; `curl /` → `<!doctype html>`;
      `curl /healthz` → `ok`.
    - **T3 Ticketing:** `docker build` OK; `docker run -p 5001:5001`; logs JSON de arranque
      (2 warns esperados: `JWT_SECRET`, `CORE_URL`); `curl /health` → `{"status":"ok"}`.
    - **T4 Notification:** escrito, build deferido (D4, `main.go` sem `func main`).
    - **T5a Reproducibilidade:** criado `web/.env.local` untracked; rebuild →
      todos os passos em `CACHED`; `grep VITE_FAKE /usr/share/nginx/html` →
      `not in image (expected)`. Prova positiva de que o build não depende de ficheiros
      não versionados (DS-05).
    - **T5b Sem segredos:** `metro-core` e `metro-ticketing` sem matches; `metro-web`
      com falso positivo nas camadas base do nginx (ver acima), sem matches nas camadas
      nossas. `docker run env` sem segredos.
    - **T5c Tamanhos:** `metro-core` 26.2 MB, `metro-ticketing` 33.1 MB,
      `metro-web` 79.6 MB — dentro do esperado.
  - **Não feito por desenho (D2/D3):** root `Dockerfile` inalterado;
    `.github/workflows/*` inalterados; job CI para estas imagens é issue separada;
    `deploy/.env.example` não tocado (Task 5 não introduz env vars).
- **Evidência:** commit pendente; PR pendente; output local de build/curl em
  `convo_log_files/2026-12-08/LOG-028-independent-dockerfiles.md`; **sem CI** (D3).

### LOG-072

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** DevOps / CD
- **Tarefa / Módulo:** `.github/workflows/ci-docker.yml`, `.github/workflows/cd.yml`, `deploy/docker-compose.dev.yml`, `docs/deploy-dev-vm.md` (spec 023)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Preparar a VM do DEI para o deploy, seguindo a indicação do colega (runner com label, CD on push, Tailscale); decisões do membro: dev e app completa. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-072-dev-vm-deploy.md`.
- **Autonomia:** 75% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 30 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** VM pronta (Docker, Tailscale na tailnet da equipa); CI publica as 3 imagens; compose de dev com 5 serviços testado localmente (todos saudáveis, login HTTPS, Core → Ticketing). Achados: o deploy não tinha label e podia cair em qualquer runner; só o Core era publicado; o link de login do Tailscale expirou (404) e as credenciais iniciais da VM vieram em claro, por isso foi recomendado mudá-las no primeiro acesso.
- **Evidência:** ramo `feature/M3-dev-vm-deploy`; spec `.ai/sdd/specs/023-dev-vm-full-stack/` (evidência em `tasks.md`); actionlint e `docker compose config`; `convo_log_files/2026-12-09/LOG-072-dev-vm-deploy.md`

### LOG-073

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** DevOps / CD
- **Tarefa / Módulo:** `deploy/Caddyfile`, `deploy/docker-compose.dev.yml`, `.github/workflows/cd.yml`, `docs/deploy-dev-vm.md` (spec 023)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** O link só funcionava no PC do membro e o browser avisava do certificado; o colega sugeriu o Tailscale Funnel. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-073-dev-vm-funnel.md`.
- **Autonomia:** 80% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 10 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Entrada `:8080` do Caddy para o Funnel e origem de login configurável; login testado através de um proxy TLS local que imita o Funnel. Erro do primeiro teste: o cliente de teste falou em HTTP simples e foi recusado pelo CSRF, como devia; refeito com o proxy TLS.
- **Evidência:** ramo `feature/M3-dev-vm-funnel`; spec `.ai/sdd/specs/023-dev-vm-full-stack/` (emenda DV-08, T7); `caddy validate` e `docker compose config`; `convo_log_files/2026-12-09/LOG-073-dev-vm-funnel.md`


### LOG-063

- **Data** — 2026-12-09
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento SDD
- **Tarefa** — Sign in com retorno à ação pretendida ([Issue #85](https://github.com/metroisjustabus/ProjectMetroASD/issues/85)).
- **Ferramenta IA** — ChatGPT Work / Codex
- **Prompt / Contexto** — Preparar a resolução das quatro issues atribuídas ao membro, sobre a develop com os PRs #77 e #79 integrados, respeitando o AGENTS.md.
- **Autonomia:** 85% (estimativa global validada pelo membro; execução técnica de código e testes pelo agente).
- **Tempo humano:** 20 min (estimativa de trabalho humano ativo validada pelo membro; não cronometrado).
- **Resultado / Erros** — Rafael confirmou que My tickets deve abrir Wallet. O plano propõe conservar a intenção de compra e o tipo selecionado, usando a autenticação existente. A spec está em `plan:draft`, para revisão humana. Ainda não foi iniciada a implementação.
- **Evidência** — [Issue #85](https://github.com/metroisjustabus/ProjectMetroASD/issues/85), [plano](../.ai/sdd/specs/019-sign-in-return/plan.md).
- **Seguimento (2026-12-09)** — Rafael aprovou o plano. O estado passou por `plan:approved` e os requisitos foram preparados em `requirements:draft`, para revisão humana.
- **Seguimento 2 (2026-12-09)** — Rafael aprovou os requisitos. O estado passou por `requirements:approved` e foi preparado o [design técnico](../.ai/sdd/specs/019-sign-in-return/design.md) em `design:draft` para revisão.
- **Seguimento 3 (2026-12-09)** — Rafael aprovou os designs (incluindo modelo e capacidade na #86). O estado passou por `design:approved` e foi preparada a [checklist de tarefas](../.ai/sdd/specs/019-sign-in-return/tasks.md) em `tasks:draft` para aprovação antes da implementação.
- **Seguimento 4 (2026-12-09)** — Rafael aprovou a checklist e autorizou a implementação. Estado `tasks:approved`.
- **Seguimento 5 (2026-12-09)** — Implementação concluída localmente. Rotas internas allowlist, seleção de tipo, fluxo Staff/Passenger e retorno Wallet, sem compra automática. Lint, 116 testes Vitest e build passaram; Chromium verificou criação de conta, refresh da intenção, compra real e login com retorno a Wallet sobre HTTPS e dois serviços. Estado SDD `implementation:done`. Sem commit/push enquanto não autorizado. Autonomia e tempo humano ainda não estimados nessa fase.
- **Seguimento 6 (2026-12-09)** — Rafael autorizou explicitamente commit, push e abertura de PR separado para `develop`. Autonomia de execução (código/testes): 100% pelo agente; supervisão/decisões pelo membro, minutos humanos não medidos. Ensaio HTTPS conjunto numa cópia temporária: intenção de compra, QR, gestão e validação Staff, ocupação e 142 testes WebApp passaram. Sem merge automático.
- **Seguimento (2026-12-10)** — Rafael pediu resolução de conflitos nos quatro PRs e execução dos testes. Integração 2026-12-10 com develop e93093d: Rotas URL do sign in preservadas com Staff Disruptions, Alerts e Notifications, sem alargar a allowlist de retorno de compra. Testes de compatibilidade de rotas acrescentados. Lint, 158 testes Vitest e build passaram. As 24 ordens de merge dos quatro ramos produziram a mesma árvore, sem conflitos. Na composição conjunta: npm ci, lint, 184 testes Vitest, build, OpenAPI e gofmt/vet/test Core passaram. Os PRs mantêm-se separados e não foram integrados em develop. Autonomia de execução: 100%; tempo humano não medido.
- **Contributo humano** — Rafael reviu e aprovou o plano, os requisitos, o design e as tarefas; decidiu o retorno de My tickets para Wallet e orientou a preservação da intenção de compra. Acompanhou a revisão dos PRs e aprovou a integração com base nos resultados apresentados.
- **Conclusão (2026-12-10)** — [PR #96](https://github.com/metroisjustabus/ProjectMetroASD/pull/96) integrado em develop após CI verde, autorização e confirmação de revisão humana pelo membro; issue #85 fechada. [Registo da integração](../convo_log_files/2026-12-10/LOG-063-sign-in-return-integration.md); deploy conjunto no [LOG-108](#log-108).

### LOG-078

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Backend
- **Tarefa / Módulo:** `services/core/internal/store/delays.go`, `internal/api/events.go`, rota `POST /api/trips/{id}/delays`, ligação do publisher em `main.go`, `contracts/openapi/core.yaml`, `deploy/seed-demo.py` (spec 027)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Pedido de 9 tarefas com um ramo e um PR cada; 4 decisões do membro (os 4 eventos, melhor esforço sem outbox, Notification via Core, estimativas marcadas) e aprovação das specs 027–030, com a redação revista, em `convo_log_files/2026-12-09/LOG-078-core-delay-events.md`. Contexto: specs 011 (recálculo e eventos) e 012 (perturbações), `contracts/events/`.
- **Autonomia:** 85% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 20 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** O staff regista atrasos e o Core publica os quatro eventos de perturbação depois do commit; repetir o mesmo atraso não cria registo nem evento. Achado do agente: o publisher do Core nunca era chamado, por isso nenhum cancelamento ou desvio chegava à Notification. Primeiro ensaio de integração falhou porque o RabbitMQ do teste ainda não estava pronto (problema do ensaio, não do código); repetido com o broker pronto, passou.
- **Evidência:** spec `.ai/sdd/specs/027-core-delay-events/`; ramo `feature/M3-core-delay-events`; testes `delays_test.go` (store e API) e `delays_integration_test.go`; todos os testes Go do Core com `-race`; verificação manual descrita na spec (T5); `convo_log_files/2026-12-09/LOG-078-core-delay-events.md`
- **Revisão do PR #100 (2026-12-10):** retomar uma viagem sem atraso fecha o registo `DELAY` anterior e publica `DisruptionResolved` (DE-10); os eventos usam a versão do horário associada à instância (DE-11). Integração com o PR #99 verificada num ramo temporário: depois de editar um horário, os eventos da viagem antiga mantêm a partida original.
- **Numeração (2026-12-10):** LOG-063 → LOG-078 e spec 019 → 027, porque os números anteriores já estavam usados nos PRs #96 a #99.

### LOG-064

- **Data** — 2026-12-09
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento SDD
- **Tarefa** — Gestão da rede e horários por Staff ([Issue #86](https://github.com/metroisjustabus/ProjectMetroASD/issues/86)).
- **Ferramenta IA** — ChatGPT Work / Codex
- **Prompt / Contexto** — Preparar a resolução das quatro issues atribuídas ao membro, sobre a develop com os PRs #77 e #79 integrados, respeitando o AGENTS.md.
- **Autonomia:** 80% (estimativa global validada pelo membro; execução técnica de código e testes pelo agente).
- **Tempo humano:** 40 min (estimativa de trabalho humano ativo validada pelo membro; não cronometrado).
- **Resultado / Erros** — Rafael escolheu implementar a gestão. O plano propõe conservar instâncias publicadas e aplicar alterações administrativas a datas ainda não materializadas; a migração e as regras de vigência requerem aprovação. A spec está em `plan:draft`, para revisão humana. Ainda não foi iniciada a implementação.
- **Evidência** — [Issue #86](https://github.com/metroisjustabus/ProjectMetroASD/issues/86), [plano](../.ai/sdd/specs/020-staff-network-management/plan.md).
- **Seguimento (2026-12-09)** — Rafael aprovou o plano. O estado passou por `plan:approved` e os requisitos foram preparados em `requirements:draft`, para revisão humana.
- **Seguimento 2 (2026-12-09)** — Rafael aprovou os requisitos. O estado passou por `requirements:approved` e foi preparado o [design técnico](../.ai/sdd/specs/020-staff-network-management/design.md) em `design:draft` para revisão.
- **Seguimento 3 (2026-12-09)** — Rafael aprovou os designs (incluindo modelo e capacidade na #86). O estado passou por `design:approved` e foi preparada a [checklist de tarefas](../.ai/sdd/specs/020-staff-network-management/tasks.md) em `tasks:draft` para aprovação antes da implementação.
- **Seguimento 4 (2026-12-09)** — Rafael aprovou a checklist e autorizou a implementação. Estado `tasks:approved`.
- **Questão de desenho** — Identificou-se que a ocupação usa DEFAULT_MAX_CAPACITY no Ticketing, e não a capacidade do template do Core. A decisão sobre edição de lotação e sincronização entre os serviços foi apresentada ao membro antes da aprovação do desenho.
- **Decisão do membro (2026-12-09)** — Rafael aprovou integrar a lotação por viagem no Core e Ticketing. Acrescentado NM-08 e detalhada a integração REST, cache e fallback no desenho, que permanece em `design:draft`.
- **Seguimento 5 (2026-12-09)** — Implementação local da migração 0005/0004, snapshots, CRUD Staff, service window, Core max_capacity e cache Ticketing concluída. Core/Ticketing go vet/test verdes; WebApp lint, 114 testes e build verdes; contrato validado. Testes reais em Chromium HTTPS confirmaram criação/ativação de linha, paragens, percurso de 7 min, partida 40 lugares, exceção, consulta pública 0/40, compra, replay concorrente 201/200 com um efeito, DUPLICATE, subida 1/40 e persistência após restart. Core parado: cache 1/40 e fallback 80. Detectado/corrigido um campo de contrato YAML inválido pelo validador e o risco de overflow na ocupação. Testes com deteção de corridas em execução. Autonomia na execução das alterações/testes: 100% pelo agente; decisões/aprovações do membro; minutos humanos não medidos (a confirmar).
- **Seguimento 6 (2026-12-09)** — Core e Ticketing passaram `go test -race ./...` (store Core 459,5 s no local, nenhuma corrida). Ensaio de integração dos quatro ramos passou 142 testes Vitest e Chromium: sign in com retorno, compra QR, ambos menus de Staff, validação e ocupação. Estado `implementation:done`. Rafael autorizou explicitamente commit, push e PR separado para develop; nenhum merge automático. Autonomia de execução 100% pelo agente, tempo humano não medido.
- **Seguimento (2026-12-10)** — Rafael pediu resolução de conflitos nos quatro PRs e execução dos testes. Integração 2026-12-10 com develop e93093d: Mantidas as rotas e eventos de perturbações do João, os contratos Notification, e o cliente CSRF generalizado. Novo teste confirma EventFacts sobre a vista real instance_templates e preserva hora/linha histórica após alteração. Go vet/test Core, Ticketing e Notification passaram, assim como Core na composição conjunta. Lint, 154 testes Vitest e build passaram. As 24 ordens de merge dos quatro ramos produziram a mesma árvore, sem conflitos. Na composição conjunta: npm ci, lint, 184 testes Vitest, build, OpenAPI e gofmt/vet/test Core passaram. Os PRs mantêm-se separados e não foram integrados em develop. Autonomia de execução: 100%; tempo humano não medido.
- **Contributo humano** — Rafael escolheu a gestão Staff em vez de seed/admin, aprovou a preservação de viagens materializadas e tomou a decisão de integrar a capacidade Core/Ticketing. Reviu e aprovou as fases SDD e autorizou a integração após acompanhamento dos testes.
- **Conclusão (2026-12-10)** — [PR #99](https://github.com/metroisjustabus/ProjectMetroASD/pull/99) integrado em develop após CI verde, autorização e confirmação de revisão humana pelo membro; issue #86 fechada. [Registo da integração](../convo_log_files/2026-12-10/LOG-064-staff-network-management-integration.md); deploy conjunto no [LOG-108](#log-108).

### LOG-079

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Frontend
- **Tarefa / Módulo:** `web/src/pages/staff/StaffDisruptions.jsx`, `web/src/api/disruptions.js`, rota `#/staff/disruptions`, menu e rodapé do staff, estilos em `App.css` (spec 028)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** O mesmo pedido de 9 tarefas e as decisões do LOG-078; specs 027–030 aprovadas pelo membro. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-079-webapp-staff-disruptions.md`. Contexto: API de perturbações (spec 012), rota de atrasos (spec 027), `design/`.
- **Autonomia:** 85% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 15 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** O staff escolhe linha, data e viagem e regista atraso, cancelamento ou desvio, resolve e retoma, vendo as paragens e o histórico. O lint apontou um setState síncrono num efeito (corrigido); um fixture de teste com hora inválida mostrou que a página partia nesse caso (passou a mostrar "—"). Desvio ao desenho: dois links no menu em vez de separadores.
- **Evidência:** spec `.ai/sdd/specs/028-webapp-staff-disruptions/` (com capturas em `evidence/`); ramo `feature/M3-webapp-staff-disruptions`; `StaffDisruptions.test.jsx` (6 testes); lint, 115 testes e build da WebApp; verificação no Chrome descrita na spec; `convo_log_files/2026-12-09/LOG-079-webapp-staff-disruptions.md`
- **Revisão do PR #101 (2026-12-10):** enquanto uma alteração é gravada, as outras ações e os seletores de linha, data e viagem ficam desativados (SD-09).
- **Numeração (2026-12-10):** LOG-064 → LOG-079 e spec 020 → 028, porque os números anteriores já estavam usados nos PRs #96 a #99.

### LOG-065

- **Data** — 2026-12-09
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento SDD
- **Tarefa** — QR Code na carteira de bilhetes ([Issue #87](https://github.com/metroisjustabus/ProjectMetroASD/issues/87)).
- **Ferramenta IA** — ChatGPT Work / Codex
- **Prompt / Contexto** — Preparar a resolução das quatro issues atribuídas ao membro, sobre a develop com os PRs #77 e #79 integrados, respeitando o AGENTS.md.
- **Autonomia:** 90% (estimativa global validada pelo membro; execução técnica de código e testes pelo agente).
- **Tempo humano:** 15 min (estimativa de trabalho humano ativo validada pelo membro; não cronometrado).
- **Resultado / Erros** — Foi proposta a biblioteca qrcode.react, compatível com React 18; o conteúdo do QR será unicamente o ID do bilhete. A spec está em `plan:draft`, para revisão humana. Ainda não foi iniciada a implementação.
- **Evidência** — [Issue #87](https://github.com/metroisjustabus/ProjectMetroASD/issues/87), [plano](../.ai/sdd/specs/021-wallet-qr/plan.md).
- **Seguimento (2026-12-09)** — Rafael aprovou o plano. O estado passou por `plan:approved` e os requisitos foram preparados em `requirements:draft`, para revisão humana.
- **Seguimento 2 (2026-12-09)** — Rafael aprovou os requisitos. O estado passou por `requirements:approved` e foi preparado o [design técnico](../.ai/sdd/specs/021-wallet-qr/design.md) em `design:draft` para revisão.
- **Seguimento 3 (2026-12-09)** — Rafael aprovou os designs (incluindo modelo e capacidade na #86). O estado passou por `design:approved` e foi preparada a [checklist de tarefas](../.ai/sdd/specs/021-wallet-qr/tasks.md) em `tasks:draft` para aprovação antes da implementação.
- **Seguimento 4 (2026-12-09)** — Rafael aprovou a checklist e autorizou a implementação. Estado `tasks:approved`.
- **Seguimento 5 (2026-12-09)** — Implementado QR SVG com margem de quatro módulos e ID textual, sem token/credenciais, usando qrcode.react@4.2.0 (licença ISC, sem novas dependências de runtime). Lint, 112 testes e build passaram. Dois bilhetes comprados no stack HTTPS foram descodificados por zbarimg com UUID exato; ecrã de 360 px sem overflow. Estado `implementation:done`. Sem commit/push até autorização. Autonomia e tempo humano ainda não estimados nessa fase.
- **Seguimento 6 (2026-12-09)** — Rafael autorizou explicitamente commit, push e abertura de PR separado para `develop`. Autonomia de execução (código/testes): 100% pelo agente; supervisão/decisões pelo membro, minutos humanos não medidos. Ensaio HTTPS conjunto numa cópia temporária: intenção de compra, QR, gestão e validação Staff, ocupação e 142 testes WebApp passaram. Sem merge automático.
- **Seguimento (2026-12-10)** — Rafael pediu resolução de conflitos nos quatro PRs e execução dos testes. Integração 2026-12-10 com develop e93093d: Mantida a dependência QR aprovada e combinadas as folhas de estilos. A posição das entradas de dependência no JSON foi ajustada sem alterar valores, evitando colisão com o scanner da #88; npm ci passou no ramo e na composição conjunta. Lint, 152 testes Vitest e build passaram. As 24 ordens de merge dos quatro ramos produziram a mesma árvore, sem conflitos. Na composição conjunta: npm ci, lint, 184 testes Vitest, build, OpenAPI e gofmt/vet/test Core passaram. Os PRs mantêm-se separados e não foram integrados em develop. Autonomia de execução: 100%; tempo humano não medido.
- **Contributo humano** — Rafael reviu e aprovou as fases SDD, os critérios de aceitação e o design da representação QR. Acompanhou a revisão dos PRs e autorizou a integração com base nas evidências.
- **Conclusão (2026-12-10)** — [PR #97](https://github.com/metroisjustabus/ProjectMetroASD/pull/97) integrado em develop após CI verde, autorização e confirmação de revisão humana pelo membro; issue #87 fechada. [Registo da integração](../convo_log_files/2026-12-10/LOG-065-wallet-qr-integration.md); deploy conjunto no [LOG-108](#log-108).

### LOG-080

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Backend / Frontend
- **Tarefa / Módulo:** `services/core/internal/api/notification.go` e cliente de serviço em `ticketing.go`; `web/src/pages/passenger/AlertsPage.jsx`, `components/FollowButton.jsx`, `api/notification.js`, `auth.js` (spec 029)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** O mesmo pedido de 9 tarefas; decisão do membro "Via Core" para chegar à Notification; specs 027–030 aprovadas. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-080-webapp-notification-preferences.md`. Contexto: `contracts/openapi/notification.yaml`, proxy da Ticketing no Core (spec 017).
- **Autonomia:** 85% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 15 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** O passageiro segue linhas, paragens e viagens e escolhe os tipos de aviso; tudo persiste após recarregar e, com a Notification em baixo, só esta página mostra o aviso. Achados do agente ao reutilizar o proxy da Ticketing: um 204 era tratado como serviço indisponível e era enviado um `Idempotency-Key` vazio; corrigidos com teste.
- **Evidência:** spec `.ai/sdd/specs/029-webapp-notification-preferences/` (capturas em `evidence/`); ramo `feature/M3-webapp-notification-preferences`; `notification_test.go` (Core) e `AlertsPage.test.jsx` (5 testes); testes Go do Core, lint, 114 testes e build da WebApp; `convo_log_files/2026-12-09/LOG-080-webapp-notification-preferences.md`
- **Revisão do PR #102 (2026-12-10):** a página Alerts mostra a linha da viagem seguida (o detalhe devolve o código da linha, não o UUID) e repetir a remoção de uma subscrição já removida conta como sucesso (NP-09, NFR3).
- **Numeração (2026-12-10):** LOG-065 → LOG-080 e spec 021 → 029, porque os números anteriores já estavam usados nos PRs #96 a #99.

### LOG-075

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Frontend
- **Tarefa / Módulo:** `services/core/internal/api/notification.go`, `contracts/openapi/core.yaml`, `web/src/pages/passenger/AlertsPage.jsx`, `web/src/api/notification.js` (spec 025)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Fazer as tarefas da Sofia que faltavam, como as anteriores; specs 024 e 025 aprovadas pelo membro. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-075-webapp-notifications.md`.
- **Autonomia:** 85% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 5 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Integrado o trabalho da Sofia (LOG-076, spec 015): a página Notifications dela passa a pedir via Core com a sessão (o JWT já não existe no browser), entra na navegação atual e sai o proxy direto do Vite; a secção duplicada em Alerts foi retirada. O caminho Core → Notification foi verificado no Chrome com um atraso real (stack local com #100). Achados: a entrada da Sofia colidia com LOG-038 (renumerada para LOG-076); #100 e #102 entram em conflito (resolução na spec 025).
- **Evidência:** ramo `feature/M3-webapp-notifications-complete`; specs `.ai/sdd/specs/015-webapp-passenger-notifications/` e `025-webapp-notifications/`; testes Core e Vitest; capturas `convo_log_files/2026-12-09/LOG-075-notices.png` e `LOG-075-notices-down.png`

### LOG-076

- **Data:** 2026-12-08
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Implementação / Frontend
- **Tarefa / Módulo:** Issue #62 (FR20; FR9 adiado por IN-01): área de notificações do passageiro na web app (spec `015-webapp-passenger-notifications`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: issue #62, `design/` (PR #64, regra 9.6 do AGENTS.md), contrato `notification.yaml` (spec 013), padrão da web do PR #53 (cliente, testes Vitest). Resumo: o agente propôs o plano; a humana decidiu acrescentar `type` à API, ramo empilhado sobre #32, design só na página nova; pediu para ver como os colegas tratam a língua; o agente encontrou a MI-09 («Single language (English)») em conflito com a web e o design em português; a humana levou a questão à equipa, que decidiu inglês, e o agente passou a página para inglês.
- **Autonomia:** 65%
- **Tempo humano:** 60 min
- **Resultado / Erros:** Notification: campo `type` em `GET /api/notifications` (tirado da `deduplication_key`, sem migração) e no contrato. Web: cliente `api/notification.js` (timeout, indisponível em erro de rede/5xx/não JSON, 401/403), página «Notifications» em inglês (MI-09) com estados de carregamento, vazio, indisponível e sessão, etiqueta por tipo, data em Europe/Lisbon, botão «Refresh», estilos só com os tokens de `design/`, proxy Vite `/notification` e fonte Parkinsans. Testes: Go do Notification verdes (`-race`, gofmt, vet); web 39 testes (15 novos), lint e build verdes em Node 20; 6 mutações apanhadas pelos testes. Revisão automática: data inválida já não deita a app abaixo e, depois de um 401/403, a página recarrega com um novo token e mostra «Try again». Verificação manual com compose + Vite: subscrição, `TripDelayed` publicado no RabbitMQ e notificação lida pelo proxy com `type: DELAY`; sem token → 401. Erro do agente: recomendou textos em português sem ver a MI-09; corrigido antes do commit (alteração descartada depois de a equipa decidir inglês).
- **Evidência:** commit `7b6116a` no ramo `feature/M3-webapp-notifications`; integrado no PR do ramo `feature/M3-webapp-notifications-complete` (ver LOG-075). Registado originalmente como LOG-038; renumerado para LOG-076 porque LOG-038 já existia em develop.

### LOG-066

- **Data** — 2026-12-09
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento SDD
- **Tarefa** — Validação de bilhetes por QR Code na área Staff ([Issue #88](https://github.com/metroisjustabus/ProjectMetroASD/issues/88)).
- **Ferramenta IA** — ChatGPT Work / Codex
- **Prompt / Contexto** — Preparar a resolução das quatro issues atribuídas ao membro, sobre a develop com os PRs #77 e #79 integrados, respeitando o AGENTS.md.
- **Autonomia:** 85% (estimativa global validada pelo membro; execução técnica de código e testes pelo agente).
- **Tempo humano:** 30 min (estimativa de trabalho humano ativo validada pelo membro; não cronometrado).
- **Resultado / Erros** — Foi proposto reutilizar a sessão e proxy Core-Ticketing, iniciar a câmara apenas por ação do Staff, disponibilizar introdução manual e preservar a chave numa tentativa com resultado desconhecido. A spec está em `plan:draft`, para revisão humana. Ainda não foi iniciada a implementação.
- **Evidência** — [Issue #88](https://github.com/metroisjustabus/ProjectMetroASD/issues/88), [plano](../.ai/sdd/specs/022-staff-ticket-validation/plan.md).
- **Seguimento (2026-12-09)** — Rafael aprovou o plano. O estado passou por `plan:approved` e os requisitos foram preparados em `requirements:draft`, para revisão humana.
- **Seguimento 2 (2026-12-09)** — Rafael aprovou os requisitos. O estado passou por `requirements:approved` e foi preparado o [design técnico](../.ai/sdd/specs/022-staff-ticket-validation/design.md) em `design:draft` para revisão.
- **Seguimento 3 (2026-12-09)** — Rafael aprovou os designs (incluindo modelo e capacidade na #86). O estado passou por `design:approved` e foi preparada a [checklist de tarefas](../.ai/sdd/specs/022-staff-ticket-validation/tasks.md) em `tasks:draft` para aprovação antes da implementação.
- **Seguimento 4 (2026-12-09)** — Rafael aprovou a checklist e autorizou a implementação. Estado `tasks:approved`.
- **Seguimento 5 (2026-12-09)** — Implementação e verificação local concluídas. Proxy Core Staff/CSRF, chave persistente por tentativa, seleção de viagem real, QR via qr-scanner@1.4.2 (MIT, lazy e processamento local) e fallback manual, resultado/histórico/ocupação. Lint, 127 testes Vitest, build, OpenAPI e Go vet/test/race Core e Ticketing passaram. Em Chromium HTTPS, QR lido por câmara de teste, confirmação explícita, entrada manual, DUPLICATE e dois POST simultâneos com mesma chave retornaram o mesmo ID (201/200), uma validação aceite para esse bilhete; ocupação preservada em replay. Lines funcionou com Ticketing parado. Erros corrigidos: nome acessível dos selects no Chromium e estado de loading assíncrono indicado pelo lint. Estado `implementation:done`; sem commit/push até autorização. Alterações e execução dos testes foram realizadas pelo agente, sob decisões/aprovações humanas; tempo humano não medido.
- **Seguimento 6 (2026-12-09)** — Rafael autorizou explicitamente commit, push e abertura de PR separado para `develop`. Autonomia de execução (código/testes): 100% pelo agente; supervisão/decisões pelo membro, minutos humanos não medidos. Ensaio HTTPS conjunto numa cópia temporária: intenção de compra, QR, gestão e validação Staff, ocupação e 142 testes WebApp passaram. Sem merge automático.
- **Seguimento (2026-12-10)** — Rafael pediu resolução de conflitos nos quatro PRs e execução dos testes. Integração 2026-12-10 com develop e93093d: Mantidos os endpoints e o cliente partilhado do Core→Notification e Ticketing, e os menus Staff de perturbações. Corrigido teste com data fixa que coincidia com o dia atual. Go vet/test Core passaram. Lint, 167 testes Vitest e build passaram. As 24 ordens de merge dos quatro ramos produziram a mesma árvore, sem conflitos. Na composição conjunta: npm ci, lint, 184 testes Vitest, build, OpenAPI e gofmt/vet/test Core passaram. Os PRs mantêm-se separados e não foram integrados em develop. Autonomia de execução: 100%; tempo humano não medido.
- **Contributo humano** — Rafael reviu e aprovou as fases SDD, incluindo confirmação explícita e idempotência em retries. Acompanhou a revisão dos PRs e autorizou a integração após os resultados dos testes.
- **Conclusão (2026-12-10)** — [PR #98](https://github.com/metroisjustabus/ProjectMetroASD/pull/98) integrado em develop após CI verde, autorização e confirmação de revisão humana pelo membro; issue #88 fechada. [Registo da integração](../convo_log_files/2026-12-10/LOG-066-staff-ticket-validation-integration.md); deploy conjunto no [LOG-108](#log-108).

### LOG-081

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Frontend
- **Tarefa / Módulo:** `web/src/pages/passenger/TripFinder.jsx`, `web/src/components/CapacityBadge.jsx` (forma compacta), `App.css` (spec 030)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** O mesmo pedido de 9 tarefas; specs 027–030 aprovadas pelo membro. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-081-webapp-planner-occupancy.md`. Contexto: spec 005 (ocupação), PR #63 (capacidade no Live Tracking), spec 017 (planeador).
- **Autonomia:** 90% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 10 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Cada linha do planeador mostra Low/Medium/Full/Unavailable da sua viagem; planeador e Live Tracking coincidem. Durante a verificação a Ticketing ficou parada por uma execução cortada e o limite de logins por IP do Core foi atingido (ambiente local, não o código).
- **Evidência:** spec `.ai/sdd/specs/030-webapp-planner-occupancy/` (capturas em `evidence/`); ramo `feature/M3-webapp-planner-occupancy`; testes em `TripFinder.test.jsx` e `CapacityBadge.test.jsx`; lint, 111 testes e build da WebApp; `convo_log_files/2026-12-09/LOG-081-webapp-planner-occupancy.md`
- **Numeração (2026-12-10):** LOG-066 → LOG-081 e spec 022 → 030, porque os números anteriores já estavam usados nos PRs #96 a #99.

### LOG-067

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Verificação / Documentação
- **Tarefa / Módulo:** `.ai/sdd/specs/003-ticketing-purchase-expiry/tasks.md`
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** O mesmo pedido de 9 tarefas; esta já estava implementada no PR #50. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-067-ticketing-purchase-closure.md`.
- **Autonomia:** 95% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 5 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Todos os critérios de aceitação têm testes que passam na `develop`; nenhuma falha encontrada. A publicação do evento `TicketExpired` no RabbitMQ não faz parte desta issue: o tipo e o payload existem em `internal/events`, mas a ligação ao job de expiração pertence à #31.
- **Evidência:** spec `.ai/sdd/specs/003-ticketing-purchase-expiry/tasks.md` (secção da issue #23); `go test ./...` da Ticketing na `develop` @ `cc4f9aa` (58 testes); `convo_log_files/2026-12-09/LOG-067-ticketing-purchase-closure.md`

### LOG-068

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Verificação / Documentação
- **Tarefa / Módulo:** `.ai/sdd/specs/004-ticketing-validation/tasks.md`
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** O mesmo pedido de 9 tarefas; esta já estava implementada no PR #51. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-068-ticketing-validation-closure.md`.
- **Autonomia:** 95% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 5 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Todos os critérios de aceitação têm testes que passam na `develop`; nenhuma falha encontrada. A unicidade é garantida na base de dados (`UNIQUE` na chave, inserida na mesma transação que o decremento), como pede o AGENTS.md §4.
- **Evidência:** spec `.ai/sdd/specs/004-ticketing-validation/tasks.md` (secção da issue #29); `go test ./...` da Ticketing na `develop` @ `cc4f9aa` (58 testes); `convo_log_files/2026-12-09/LOG-068-ticketing-validation-closure.md`

### LOG-069

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Verificação / Documentação
- **Tarefa / Módulo:** `.ai/sdd/specs/005-ticketing-occupancy/tasks.md`
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** O mesmo pedido de 9 tarefas; esta já estava implementada no PR #52. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-069-ticketing-occupancy-closure.md`.
- **Autonomia:** 95% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 5 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Todos os critérios de aceitação têm testes que passam na `develop`; nenhuma falha encontrada. DUPLICATE, REJECTED e replays não contam para a ocupação (AGENTS.md §4.3).
- **Evidência:** spec `.ai/sdd/specs/005-ticketing-occupancy/tasks.md` (secção da issue #33); `go test ./...` da Ticketing na `develop` @ `cc4f9aa` (58 testes); `convo_log_files/2026-12-09/LOG-069-ticketing-occupancy-closure.md`

### LOG-070

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Verificação / Frontend
- **Tarefa / Módulo:** `.ai/sdd/specs/006-webapp-ticket-store-wallet/` (T7 e capturas em `evidence/`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** O mesmo pedido de 9 tarefas; esta já estava implementada no PR #53, faltando o T7 (capturas). Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-070-webapp-ticket-store-closure.md`.
- **Autonomia:** 95% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 5 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Os quatro critérios de aceitação confirmados por testes e no Chrome; a carteira coincide com o backend (9 ativos, 2 expirados). Nenhuma falha encontrada.
- **Evidência:** spec `.ai/sdd/specs/006-webapp-ticket-store-wallet/` (capturas em `evidence/`); lint, 109 testes e build da WebApp na `develop` @ `cc4f9aa`; `convo_log_files/2026-12-09/LOG-070-webapp-ticket-store-closure.md`

### LOG-082

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Mensageria
- **Tarefa / Módulo:** `services/ticketing/main.go`, `internal/api/tickets.go`, `internal/expiry/job.go`, `internal/store/tickets.go` (spec 024)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Fazer as tarefas da Sofia que faltavam, como as anteriores; specs 024 e 025 aprovadas pelo membro. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-082-ticketing-events.md`.
- **Autonomia:** 85% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 5 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Os dois eventos passam a ser publicados e consumidos pela Notification (verificado na stack local). Achado: um bilhete que gasta a última viagem fica EXPIRED pela validação e não gera TicketExpired; proposto seguimento.
- **Evidência:** ramo `feature/M3-ticketing-events`; spec `.ai/sdd/specs/024-ticketing-events/`; testes Go da Ticketing (incl. `-race`); `convo_log_files/2026-12-09/LOG-082-ticketing-events.md`
- **Numeração (2026-12-10):** LOG-074 → LOG-082, porque o número anterior já estava usado no PR #68.

### LOG-077

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Frontend
- **Tarefa / Módulo:** `web/src/components/pickers/`, `web/src/pages/passenger/TripFinder.jsx`, `NetworkPage.jsx`, `web/src/pages/staff/StaffInspection.jsx` (spec 026)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Componentes próprios em vez dos nativos; paragens escolhidas por linha; linha em construção indisponível; aplicar em todo o develop. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-077-webapp-pickers.md`.
- **Autonomia:** 85% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 5 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Componentes acessíveis por teclado, com os tokens do design; L4 listada como «Under construction» e não escolhível. Verificação no Chrome encontrou sobreposição de CSS genérico de botões e falta de espaço no cartão escuro; corrigidos.
- **Evidência:** ramo `feature/M3-webapp-pickers`; spec `.ai/sdd/specs/026-webapp-pickers/`; Vitest (119), lint, build; capturas `convo_log_files/2026-12-09/LOG-077-*.png`

### LOG-083

- **Data:** 2026-12-10
- **Membro:** João Canais
- **Fase SDLC:** Documentação / Governance
- **Tarefa / Módulo:** `convo_log_files/` (19 ficheiros), `docs/AI_LOGS.md`, `docs/planning/Guia_Reg_IA.md` e a linha de aprovação da spec 023
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Rever a redação de todos os prompts do João Canais, sem alterações drásticas. Prompts com a redação revista em `convo_log_files/2026-12-10/LOG-083-prompt-wording.md`.
- **Autonomia:** 90% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 5 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Prompts com ortografia, clareza e tom corrigidos; pedidos e decisões iguais. Como o texto deixou de ser literal, a indicação «texto integral» passou a «redação revista». Os registos dos outros membros não foram alterados. Os registos que ainda estão em PRs abertos foram revistos nos respetivos ramos.
- **Evidência:** ramo `docs/M3-ai-logs-prompts`; `convo_log_files/2026-12-10/LOG-083-prompt-wording.md`

### LOG-071

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Fase SDLC:** Medição / Análise
- **Tarefa / Módulo:** `docs/report/ai-metrics.md`, `ai-metrics-data.md`, `ai-log-gaps.md` (gerados), `docs/AI_LOGS.md` (LOG-059, LOG-060)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** O mesmo pedido de 9 tarefas; decisão do membro: autonomia e tempo em falta nos seus registos preenchidos como estimativa marcada. Prompts com a redação revista em `convo_log_files/2026-12-09/LOG-071-ai-metrics-update.md`.
- **Autonomia:** 85% (estimativa do agente, a confirmar pelo membro)
- **Tempo humano:** 10 min (estimativa do agente, a confirmar pelo membro)
- **Resultado / Erros:** Números refeitos sobre 62 registos, incluindo este (58 verificados, autonomia média 81 %, 850 min de tempo humano registado, que é um mínimo porque só 22 registos o têm). Achado: 35 registos ainda têm campos por preencher, a maioria sem tempo humano; fica para os autores (T1).
- **Evidência:** `bash docs/report/ai_metrics.sh` na `develop` @ `cc4f9aa`; spec `.ai/sdd/specs/007-ai-metrics-analysis/`; `convo_log_files/2026-12-09/LOG-071-ai-metrics-update.md`
- **Revisão do PR #108 (2026-12-10):** os números repetidos foram corrigidos: os registos LOG-063 a LOG-066 dos PRs #100 a #103 passaram a LOG-078 a LOG-081 e as specs 019 a 022 passaram a 027 a 030. Os números originais ficam nos PRs #96 a #99. As métricas voltam a ser geradas depois de integrar os PRs.


### LOG-074
- **Data:** 2026-12-08
- **Membro:** Rodrigo Rodrigues
- **Fase SDLC:** Implementação / Infra
- **Tarefa / Módulo:** Tarefa 30 — Logs e observabilidade centralizados (NFR7)
- **Ferramenta IA:** Claude (Opus)
- **Prompt / Contexto:** Contexto: `services/core`, `services/ticketing`, `services/notification`, `AGENTS.md`, NFR7. Resumo: verificar e padronizar o uso de `slog` JSON e health checks profundos em todos os serviços.
- **Autonomia:** 80%
- **Tempo humano:** 45 min
- **Resultado / Erros:** O Ticketing e o Notification já implementavam `request_id` e health checks profundos (integrados por outros membros nas specs 003 e 014). No Core, foi adicionado o `RequestIDMiddleware` e o `structuredLogger` passou a incluir o `request_id`. O `docs/architecture.md` foi atualizado com a secção de Observabilidade. Testes e validação manual (via `curl` com `X-Request-ID`) passaram nos 3 serviços. Nota: O teste `TestTripExistsOK` em `services/ticketing/internal/coreclient` falhou esporadicamente por timeout de rede local no Windows, não estando relacionado com esta tarefa.
- **Evidência:** `services/core/internal/api/middleware.go`; `services/core/internal/api/router.go`; `docs/architecture.md`; commit pendente; PR pendente.

### LOG-100

- **Data:** 2026-12-08
- **Membro:** Rodrigo Rodrigues
- **Fase SDLC:** Documentação / Processo
- **Tarefa / Módulo:** Tarefa 31 — Arquitetura, Traceability e CI/CD (PROCESS)
- **Ferramenta IA:** Claude (Opus)
- **Prompt / Contexto:** Contexto: `docs/requirements.md`, `docs/architecture.md`, `.github/workflows/`, `AGENTS.md`. Resumo: criar o documento técnico do relatório final em `docs/report/architecture-and-processes.md`.
- **Autonomia:** 90%
- **Tempo humano:** 30 min
- **Resultado / Erros:** Criado `docs/report/architecture-and-processes.md` com as secções de Arquitetura, Matriz de Traceability (FR/NFR -> PR) e Pipeline de CI/CD. Atualizado o estado em `docs/deliveries.md`.
- **Evidência:** `docs/report/architecture-and-processes.md`; commit `bb28914`; PR #80.
- **Integração (2026-12-11, João Canais, Claude Code Opus 5.5):** LOG-059 → LOG-100 e spec 017 → 033, porque os números já estavam usados na `develop` (LOG-084 a LOG-099 ficam para os PRs #117 a #120). O documento foi atualizado para o estado atual da `develop`: WebApp → Core → Notification, imagens e deploy da VM de dev, testes que mudaram de ficheiro, FR9 pendente da decisão IN-01.

### LOG-095

- **Data:** 2026-12-10
- **Membro:** JLDuni
- **Fase SDLC:** SDD / Verificação
- **Tarefa / Módulo:** Issue #91, T1 — baseline local (NFR1–NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Executar apenas T1 da spec 031 e registar a baseline.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** O ficheiro `.status` está em falta. A execução aguarda registo humano de `tasks:approved` conforme AGENTS.md §7. T1 permanece por concluir.
- **Evidência:** [LOG-095 report](../test-evidence/issue-91/T1-baseline.md); revisão `7eb231b`.

### LOG-096

- **Data:** 2026-12-10
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Integração
- **Tarefa / Módulo:** Issue #91, T1 — baseline local (NFR1–NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Retomar T1 após aprovação humana e verificar a baseline com Compose.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 15 min (estimativa retroativa)
- **Resultado / Erros:** Compose, horários e rede em Chromium, sessões Staff e Passageiro, APIs e fila verificados. A WebApp não expõe notificações nesta revisão. T1 ficou por concluir. Serviços locais parados com volumes preservados.
- **Evidência:** [LOG-096 report](../test-evidence/issue-91/T1-baseline.md); revisão `7eb231b`.

### LOG-097

- **Data:** 2026-12-10
- **Membro:** JLDuni
- **Fase SDLC:** Integração / Verificação
- **Tarefa / Módulo:** Issue #91, T1 — baseline local após merge (NFR1–NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Integrar develop, preservar os registos e verificar a baseline na revisão resultante.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 15 min (estimativa retroativa)
- **Resultado / Erros:** Merge resolvido; confirmada a ancestralidade de develop. Compose, rede, horários, sessões, Ticketing, Notification e RabbitMQ passaram. Em Chromium, Notifications do passageiro respondeu 200 e mostrou a lista vazia. T1 concluído; T2 por iniciar.
- **Evidência:** commit de merge `a064267`; [LOG-097 report](../test-evidence/issue-91/T1-baseline.md).

### LOG-089

- **Data:** 2026-12-10
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Integração
- **Tarefa / Módulo:** Issue #91, T2 — falha e recuperação de Notification (NFR1, NFR2)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Executar apenas T2 com Notification parado, RabbitMQ disponível e recuperar a entrega ao passageiro subscrito.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** Notificações indisponíveis com HTTP 503; rede e horários mantiveram HTTP 200. Um evento ficou em fila e foi entregue ao passageiro após reinício, com estado SENT. Fila e DLQ sem mensagens. T2 concluído.
- **Evidência:** [LOG-089 report](../test-evidence/issue-91/T2-notification-recovery.md); revisão `a064267`.

### LOG-090

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Integração
- **Tarefa / Módulo:** Issue #91, T3 — falha e recuperação de Ticketing (NFR1, NFR2)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Parar apenas Ticketing, verificar rede/horários e repetir o pedido na WebApp após recuperação.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** Catálogo 503 e estado indisponível durante a falha. Notification, rede e horários mantiveram-se disponíveis. Uma tentativa imediata recebeu 503 após o arranque. Após confirmação do proxy Core, “Try again” devolveu 200 e quatro cartões. T3 concluído.
- **Evidência:** [LOG-090 report](../test-evidence/issue-91/T3-ticketing-recovery.md); revisão `3a37768`.

### LOG-091

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Integração
- **Tarefa / Módulo:** Issue #91, T4 — idempotência de compra e validação (NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Executar sequências independentes de pedido inicial, repetição e conflito contra Ticketing local.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:** Ambas retornaram 201/200/409. Após cada resposta, as leituras confirmaram um bilhete comprado, uma validação aceite, uma viagem consumida e um incremento de ocupação na viagem original. T4 concluído.
- **Evidência:** [LOG-091 report](../test-evidence/issue-91/T4-ticketing-idempotency.md); revisão `ff215a7`.

### LOG-092

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Integração
- **Tarefa / Módulo:** Issue #91, T5 — deduplicação de notificações (NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Entregar o mesmo evento, um evento equivalente e uma ocorrência distinta e verificar logs e resultados por passageiro.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** O consumidor confirmou a duplicação pelo ID e processou o evento equivalente sem criar notificações. Cada subscritor recebeu uma notificação por ocorrência. O controlo sem subscrição permaneceu vazio, assim como a DLQ. T5 concluído.
- **Evidência:** [LOG-092 report](../test-evidence/issue-91/T5-notification-deduplication.md); revisão `ab1ad53`.

### LOG-093

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Integração
- **Tarefa / Módulo:** Issue #91, T6 — repetição e evidência para #34 (NFR1–NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Repetir a verificação integrada em Compose, cruzar os critérios com a evidência e documentar os limites.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** R1–R6 verificados. O primeiro ensaio combinado atingiu o limite de registos de contas. A repetição em volumes novos reutilizou as contas de T4 para T5. Passaram Go race, vet, testes de integração RabbitMQ, 184 testes WebApp, lint e build após npm ci. Estado `implementation:done`.
- **Evidência:** [LOG-093 report](../test-evidence/issue-91/T6-handoff.md); revisão `4ba71ef`.

### LOG-094

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Documentação / Verificação
- **Tarefa / Módulo:** Issue #91 — consolidação das evidências T1–T6 (NFR1–NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Reunir os relatórios, artefactos, referências e procedimento de reprodução para revisão da issue #34.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** Organizados seis relatórios e artefactos sem duplicações exatas. Inventário identifica registos em falta. Ligações relativas e seis capturas verificadas. Cenários não repetidos.
- **Evidência:** [Índice](../test-evidence/issue-91/README.md); [LOG-094-issue-91-evidence-consolidation.md](../convo_log_files/2026-12-11/LOG-094-issue-91-evidence-consolidation.md).

### LOG-098

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Integração / Verificação
- **Tarefa / Módulo:** Issue #91 — correções da revisão do PR #119 (NFR1–NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Integrar develop, resolver a numeração, corrigir o launcher, repetir os cenários e registar as decisões ainda pendentes.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** Merge com os dois históricos preservados, spec 034 e registos LOG-089 a LOG-097. Porta 8080 e verificação do HTML WebApp acrescentadas. Launcher executado em Linux com volumes novos, exit 0 e limpeza confirmada. R6 verificado. Acordo da equipa e métricas por confirmar.
- **Evidência:** [Registo da conversa](../convo_log_files/2026-12-11/LOG-098-issue-91-pr-119-review.md); [execução do launcher](../test-evidence/issue-91/launcher-review-run.md); [mapa de numeração](../test-evidence/issue-91/review-119.md); merge `f495ed5`.

### LOG-101

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Testes
- **Tarefa / Módulo:** Issue #93, T1 — piloto de mutação (NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Escolher ferramenta Go, fixar versão e executar um mutante isolado na validação de bilhetes.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** Cinco testes de controlo passaram. O mutante aritmético foi detetado pelo teste de dedução. A ferramenta emitiu diagnósticos de descoberta, mas o código mutado compilou e executou o teste. Piloto excluído dos totais da campanha.
- **Evidência:** `convo_log_files/2026-12-11/LOG-101-issue-93-t1-mutation-pilot.md`; [test-evidence/issue-93/T1-tool-pilot.md](../test-evidence/issue-93/T1-tool-pilot.md); revisão `483323b`.

### LOG-102

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Testes
- **Tarefa / Módulo:** Issue #93, T2 — baseline Ticketing (NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Executar suite normal, concorrência com race e o comando exato do executor sobre código original.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** As três verificações passaram. Dois testes concorrentes sem corrida detetada e cinco testes de referência verdes sem mutação. T2 concluído.
- **Evidência:** `convo_log_files/2026-12-11/LOG-102-issue-93-t2-baseline.md`; [test-evidence/issue-93/T2-baseline.md](../test-evidence/issue-93/T2-baseline.md); revisão `b283d8c`.

### LOG-103

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Testes
- **Tarefa / Módulo:** Issue #93, T3 — campanha de mutação (NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Executar a campanha com a versão e âmbito definidos, sem alterar testes, e reconciliar os resultados.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 60 min (estimativa retroativa)
- **Resultado / Erros:** 50 gerados, 15 detetados, 23 sobreviventes, 8 erros de compilação e 4 duplicados. Taxa conclusiva 39,47% (15/38). A ferramenta conta erros de compilação no numerador e apresenta 50%. T3 concluído.
- **Evidência:** `convo_log_files/2026-12-11/LOG-103-issue-93-t3-campaign.md`; [test-evidence/issue-93/T3-campaign.md](../test-evidence/issue-93/T3-campaign.md); revisão `b283d8c`.

### LOG-104

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Testes
- **Tarefa / Módulo:** Issue #93, T4 — eficácia dos testes de validação (NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Analisar invariantes, reforçar cobertura de um sobrevivente relevante e repetir a campanha.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:** Novo subteste verifica a paragem, o saldo devolvido na repetição e conflito ao mudar a paragem. Suite, race e controlo passaram. Mutantes 4, 23 e 24 detetados; score passou de 39,47% para 47,37% com o mesmo denominador. T4 concluído.
- **Evidência:** `convo_log_files/2026-12-11/LOG-104-issue-93-t4-effectiveness.md`; [test-evidence/issue-93/T4-effectiveness.md](../test-evidence/issue-93/T4-effectiveness.md); revisão `ee7a708` com alteração de teste documentada.

### LOG-105

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Testes
- **Tarefa / Módulo:** Issue #93, T5 — reprodução e entrega para issue #34 (NFR3)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Reproduzir as campanhas em checkouts limpos, verificar a evidência e documentar M1–M4 sem impor um limiar de score.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** O primeiro acesso ao proxy Go falhou no sandbox. A repetição com acesso à rede confirmou 15/38 (39,47%) na campanha original e 18/38 (47,37%) após o reforço. Suite, race e ligações verificadas. M1–M4 satisfeitos e T5 concluído.
- **Evidência:** [Registo da conversa](../convo_log_files/2026-12-11/LOG-105-issue-93-t5-handoff.md); [índice de evidência](../test-evidence/issue-93/README.md); revisões `b283d8c` e `ee7a708` com o patch de teste registado.

### LOG-106

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Integração / Verificação
- **Tarefa / Módulo:** Issue #93 — correções da revisão do PR #120 (NFR3, NFR8)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Confirmar a base, integrar develop, resolver a numeração e documentar os requisitos da reprodução.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** Base develop confirmada. Registos LOG-101–LOG-105, spec 032 preservada. Testes de validação com race passaram após acesso à cache de Go. Campanhas e pontuações preservadas. Confirmada a ancestralidade das duas revisões. Acordo da equipa e métricas por confirmar.
- **Evidência:** [Registo da conversa](../convo_log_files/2026-12-11/LOG-106-issue-93-pr-120-review.md); [revisão e verificações](../test-evidence/issue-93/pr-120-review.md); merge `c48c311`.
### LOG-107

- **Data:** 2026-12-10
- **Membro:** Rafael Gomes
- **Fase SDLC:** Revisão de código (NFR8)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Rever PRs do João Canais, preparar comentários, aguardar autorização de publicação e rever as correções.
- **Autonomia:** 75% (estimativa global validada pelo membro). Rafael conduziu a revisão, incluindo a leitura própria dos PRs que reportou, e reviu e aprovou o feedback antes da publicação. O agente apoiou a análise técnica e a redação dos comentários.
- **Tempo humano:** 30 min (estimativa de trabalho humano ativo validada pelo membro; não cronometrado).
- **Resultado / Erros:** Quatro comentários revistos e aprovados por Rafael antes de serem publicados nos PRs #100, #101, #102 e #108: ciclo de vida de atrasos e dados históricos, operações concorrentes na UI, código de linha e repetição de DELETE, colisão de numeração de specs e logs. Correções revistas e PRs integrados.
- **Evidência:** [Registo da sessão](../convo_log_files/2026-12-10/LOG-107-review-joao-canais.md).

### LOG-108

- **Data:** 2026-12-10
- **Membro:** Rafael Gomes
- **Fase SDLC:** Integração, testes, gestão de configuração e operações (NFR1, NFR5, NFR7, NFR8)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Resolver conflitos, testar, integrar os quatro PRs próprios, fechar as issues e verificar o deploy de develop.
- **Autonomia:** 90% (estimativa global validada pelo membro). 100% na execução técnica; Rafael coordenou a integração, acompanhou as revisões e os resultados dos testes, tomou as decisões de merge e encerramento e confirmou a revisão por outro membro.
- **Tempo humano:** 20 min (estimativa de trabalho humano ativo validada pelo membro; não cronometrado).
- **Resultado / Erros:** 24 ordens de merge produziram a mesma árvore; 184 testes Vitest, lint, build, OpenAPI e Go vet/test passaram. PRs #96–99 integrados, issues #85–88 fechadas. Workflow final 48634048978 bem-sucedido e verificações HTTP do ambiente público confirmadas. Não foram efetuadas compras ou validações reais no deploy.
- **Evidência:** [Registo da sessão](../convo_log_files/2026-12-10/LOG-108-integration-merge-deploy.md), [CI/CD](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48634048978).
- **Nota:** Os LOG-063–066 descrevem a implementação e os seguimentos individuais; evitar dupla contagem dos testes conjuntos e tempo humano.

### LOG-109

- **Data:** 2026-12-10
- **Membro:** Rafael Gomes
- **Fase SDLC:** Revisão de infraestrutura, código e documentação (NFR5, NFR7, PROCESS)
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Rever os PRs de layonxd e preparar os comentários para aprovação antes de os publicar.
- **Autonomia:** 75% (estimativa global validada pelo membro). Rafael conduziu a revisão, incluindo a leitura própria dos PRs que reportou, com análise técnica e propostas de feedback apoiadas pelo agente. A publicação ficou dependente da autorização de Rafael.
- **Tempo humano:** 20 min (estimativa de trabalho humano ativo validada pelo membro; não cronometrado).
- **Resultado / Erros:** PR #67 arrisca interromper a UI no Funnel; PR #68 ainda tem conflito; PR #80 parece substituído pelo #116; PR #116 tem mapeamento de rastreabilidade incorreto. Corrigida a identificação das issues associadas nas propostas de comentários. Nenhum comentário publicado.
- **Evidência:** [Registo da sessão](../convo_log_files/2026-12-10/LOG-109-review-layonxd.md).

### LOG-110

- **Data:** 2026-12-11
- **Membro:** Rafael Gomes
- **Fase SDLC:** Integração / Verificação
- **Tarefa / Módulo:** Resolução da colisão de numeração no PR #121 (NFR8).
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Integrar develop, preservar os registos da issue #93 e renumerar apenas as três entradas de Rafael em colisão.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 10 min (estimativa retroativa)
- **Resultado / Erros:** LOG-101 a LOG-103 da issue #93 preservados. Os três registos de Rafael passaram para LOG-107 a LOG-109 e mantiveram datas, métricas e evidências. Atualizadas as referências ao deploy conjunto. PR sem alterações de código.
- **Evidência:** [PR #121](https://github.com/metroisjustabus/ProjectMetroASD/pull/121), [revisão dos PRs de João Canais](#log-107), [integração e deploy](#log-108), [revisão dos PRs de layonxd](#log-109).

### LOG-085

- **Data:** 2026-12-10
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Testes / Segurança
- **Tarefa / Módulo:** Issue #92 (NFR3, NFR8, MI-08): análise estática de segurança e teste de carga com k6 da compra e da validação (spec `031-security-load-tests`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: issue #92, AGENTS.md §3, §4 e §6, contratos `core.yaml` e `ticketing.yaml`, `docs/authentication.md`, compose local. Resumo: o agente correu o gosec e o npm audit em Docker (só leitura) e escreveu a spec 031 com seis decisões (pasta `deploy/k6/`, relatório em `docs/report/`, caminho real via Caddy, aceitar os achados, 20 pedidos); a humana aprovou e pediu um `deploy/.env` com valores locais aleatórios (não versionado).
- **Autonomia:** 75%
- **Tempo humano:** 25 min
- **Resultado / Erros:** gosec v2.21.4: 12 achados (11 × G104 em `Close()`, 1 × G202 falso positivo), aceites. npm audit: 0 em produção, 8 só em ferramentas de desenvolvimento (Vite/Vitest), aceites. k6 v0.57.0 pela stack local: compra com 20 pedidos simultâneos e a mesma chave → 1 bilhete (1 × 201, 19 × 200), validação → 1 validação `ACCEPTED`, viagens 10 → 9, ocupação 0 → 1; contagens confirmadas na base de dados do Ticketing; controlo negativo com chaves diferentes → 20 bilhetes. Relatório em `docs/report/testes-seguranca-carga.md`. Erros do agente: usou `Intl` no k6, que não existe nesse runtime (corrigido com a regra de hora de verão da UE, verificada contra `Intl`); caminhos do Git Bash no `run.sh` (corrigido com `pwd -W`). Uma terceira execução seguida recebeu `429` no registo: o limite de 5 registos por IP em 15 minutos do Core (spec 010) a funcionar; documentado no `run.sh` e no relatório, e o teste repetido após reiniciar o Core deu os mesmos resultados. Na verificação final dos critérios, o agente viu que os passos de reprodução usavam o projeto `deploy`, mas o compose chama-se `metroisjustabus` (`name:`); corrigido o valor por omissão do `run.sh` e o relatório. O RabbitMQ novo não arranca nesta máquina; usado o volume do compose `metro62`.
- **Evidência:** ramo `feature/M3-security-load-tests`, commit `7c59be0`, PR #118

### LOG-111

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Fase SDLC:** Testes / Segurança / Implementação
- **Tarefa / Módulo:** Revisão de segurança, correções e capítulo de segurança do relatório (spec `031-security-load-tests`, issue #92, NFR1, NFR3, NFR8)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Corrigir os PRs da Sofia (#117 e #118), concluir a tarefa de segurança, corrigir o que fosse encontrado e documentar a segurança para o relatório. Contexto: AGENTS.md §2, §3 e §6, `docs/authentication.md`, código dos três serviços, `deploy/` e CI.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 120 min (estimativa retroativa)
- **Resultado / Erros:** Oito problemas corrigidos (SEC-01 a SEC-08). O mais grave: os limites de login eram partilhados por todos atrás do Caddy, e 31 pedidos anónimos bloqueavam o login de toda a gente; reproduzido antes e confirmado depois. govulncheck: 54, 54 e 44 vulnerabilidades → 0; trivy: 0 altas ou críticas nas quatro imagens. Decisão humana: passar do Go 1.23 para o 1.26. Testes: Go com `-race` nos três serviços, 184 testes da WebApp, 34 ataques recusados, k6 de compra e validação, e percurso completo no browser. Erros do agente: encheu o disco da máquina com imagens e caches de Docker, o que obrigou a reiniciar o Docker; duas verificações do `security-check.py` deram falsos alarmes (porta 5000 do AirPlay e caminho `../..`), corrigidas. Por confirmar na VM: limites por visitante através do Funnel.
- **Evidência:** commits `74dab59` e seguintes, PR #118; [registo da conversa](../convo_log_files/2026-12-11/LOG-111-security-review.md); [relatório](report/seguranca.md)

### LOG-084

- **Data:** 2026-12-10
- **Membro:** Sofia Saraiva
- **Fase SDLC:** Verificação / Governance
- **Tarefa / Módulo:** Issue #94 (NFR8): rever as specs em `implementation:in-progress`, fechar as concluídas e consolidar a lista final das specs (`docs/report/estado-specs.md`)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Contexto: issue #94, AGENTS.md §7, `.status` e `tasks.md` das specs na `develop`. Resumo: a humana pediu para começar pelas suas cinco specs e correr tudo em Docker; depois, para continuar com as specs dos outros membros. O agente fez o inventário das 37 specs (11 em `implementation:in-progress`, 1 em `plan:draft`) e verificou PRs, CI, testes, documentação e registos de IA das cinco.
- **Autonomia:** 80%
- **Tempo humano:** 20 min
- **Resultado / Erros:** PRs #57–#61 merged a 2026-12-08; CI da `develop` verde nos 12 jobs (run 48634048978). Em Docker, na `develop` em `72531f6`: gofmt, vet e `go test -race` passam no core, ticketing e notification; os testes de integração passam com RabbitMQ 4.1; os esquemas e exemplos dos eventos validam. As tarefas de documentação em falta (010 T6, 011 T7, 012 T8) já estavam feitas na `develop` e foram assinaladas; as cinco specs passam a `implementation:done`, com uma secção «Closure review» em cada `tasks.md`. Plano_Tarefas: tarefas 26–29 passam a «Concluído». Specs dos outros membros (só evidência, sem repetir testes): 010-authentication e 012-trip-disruptions passam a `implementation:done` (PRs #73 e #74, CI verde, issues fechadas, eventos pela spec 027); 011-trip-delay-recalculation e 013-webapp-network-consultation ficam em curso à espera de uma validação da equipa; 023-dev-vm-full-stack e 007-ai-metrics-analysis ficam em curso com as tarefas restantes indicadas; 008-webapp-design-system continua em `plan:draft` e precisa de decisão humana. Lista final em `docs/report/estado-specs.md`: 31 `done`, 4 em curso, 1 `plan:draft`, 1 modelo. Pontos para a equipa: a linha da decisão 8 no AGENTS.md §3.2 está desatualizada (a spec 029 passou a WebApp a falar com o Notification através do Core); FR9 continua à espera de IN-01; a tabela «Current state» do `architecture.md` está desatualizada; há números de spec repetidos (003, 010–013, 015). Erros do agente: a revisão das cinco specs foi feita commit e push sem avisar claramente que a issue cobria todas as specs (corrigido: `Refs #94` e continuação no mesmo ramo); o primeiro RabbitMQ de teste não arrancou (`.erlang.cookie: eacces`, problema conhecido desta máquina); os testes de integração foram repetidos com o broker do compose local.
- **Evidência:** ramo `feature/M3-sdd-specs-review`, commit `8c3b391` (specs da Sofia) e commit seguinte (restantes specs e lista final); PR por abrir

### LOG-112

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Fase SDLC:** SDD / Documentação
- **Tarefa / Módulo:** Atualização do estado das specs no PR #117 (issue #94, NFR8)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Corrigir o PR #117 da Sofia: resolver o conflito e atualizar a lista de specs.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** Lista passou de 37 para 44 specs e foi comparada com os ficheiros `.status`. As specs 009-independent-dockerfiles, 015-m2-docker-compose e 033-m3-report-docs passaram a `implementation:done`, porque o trabalho está na `develop` com CI verde; falta a confirmação do autor. Nenhum estado de aprovação foi alterado.
- **Evidência:** PR #117; [estado-specs.md](report/estado-specs.md)

### LOG-113

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Fase SDLC:** Deploy / Segurança
- **Tarefa / Módulo:** Aplicar o Caddyfile novo em cada deploy na VM (spec `031-security-load-tests`, issue #92, NFR5)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Fazer merge dos PRs #117 e #118 e acabar o que faltava neles, incluindo a verificação na VM.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** Depois do merge do #118, o login, a compra e os alertas funcionavam na VM, mas faltavam os cabeçalhos de segurança: o Compose não recria o Caddy quando só muda o ficheiro montado. O agente não previu isto no #118. Causa reproduzida localmente; o `cd.yml` recria o Caddy e verifica os cabeçalhos.
- **Evidência:** commit `f9bfb33`, PR #124, CI run 48833508534; [verificação na VM](report/seguranca.md)

### LOG-114

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Fase SDLC:** Deploy / Infra
- **Tarefa / Módulo:** Estratégia de deployment e ambiente de produção (spec `036-production-deployment`, issue #36, NFR1, NFR3, NFR5, NFR7)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Fazer a estratégia de deployment da issue #36 e preparar o servidor de produção de outro membro. Contexto: AGENTS.md, `cd.yml`, compose de development, Caddyfile e código de arranque dos três serviços.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 120 min (estimativa retroativa)
- **Resultado / Erros:** Decisões humanas: Blue/Green, servidor de outro membro, lançamento por push na `main` com merge humano, conta de staff criada a partir de secrets. Implementado e ensaiado localmente: seis trocas sob carga sem falhas, recusa de versões avariadas e retrocesso. O ensaio revelou erros do agente, corrigidos: um lançamento falhado deixava o retrocesso sem destino, e uma configuração errada do Caddy só era detetada depois da troca. Ensaio no servidor de produção (Debian 13), por SSH com a chave de João Canais: três trocas sob carga, 14 187 leituras e 783 compras sem falhas; apagado no fim. O agente não previu que o primeiro script, lido pela ligação SSH, seria consumido por um comando, e teve de o repetir a partir de um ficheiro. Primeira versão em produção: PR #128 para a `main`, lançamento aprovado por João Canais e endereço público apontado para ela; verificado por fora com contas de staff e de passageiro. A app anterior do servidor foi parada, sem ser apagada.
- **Evidência:** PRs #126, #127 e #128; [run 48862391127](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48862391127); [tarefas e resultados dos ensaios](../.ai/sdd/specs/036-production-deployment/tasks.md); [registo da conversa](../convo_log_files/2026-12-11/LOG-114-production-deploy.md)

### LOG-115

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação / Diagnóstico
- **Tarefa / Módulo:** Spec 035, T1 — sincronização da rede Staff e Passageiro (FR2–FR5, FR7, FR9, FR20, NFR8).
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Reproduzir quatro sintomas com sessões separadas, comparar viagens publicadas e novas e localizar o primeiro ponto de divergência.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:** Com vigência controlada em 2026-12-19, a paragem partilhada saiu da L3 e manteve-se na L2. A nova paragem chegou ao Core, ao diagrama da linha e à viagem, mas o mapa da rede não desenhou o respetivo marcador. A alteração de Aeminium acresceu três minutos a partir desse ponto no sentido OUTBOUND. A notificação foi entregue sem nome ou código da linha. Teste de regressão Core passou; recursos locais removidos. T1 concluído.
- **Evidência:** [Registo da conversa](../convo_log_files/2026-12-11/LOG-115-staff-network-passenger-sync-t1.md); [reprodução local](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T1-reproduction.md); revisão `6a5f9b7`.

### LOG-116

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação
- **Tarefa / Módulo:** Spec 035, T2 — propagação da rede no Core (FR2–FR5, NFR8).
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Usar T1 para verificar as leituras públicas, a vigência das versões, as ocorrências repetidas, os horários nos dois sentidos e a preservação das viagens publicadas.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:** O Core devolveu a versão correta antes e na data de vigência. A sequência e os horários refletiram as alterações nos dois sentidos. Aeminium passou de 8 para 11 minutos após a partida em OUTBOUND, e o acréscimo começou na paragem seguinte em INBOUND. Os horários publicados e o cancelamento ativo mantiveram-se. O teste de regressão passou. A suíte completa passou após execução com acesso a loopback. Sem alterações ao código de produção.
- **Evidência:** [Registo da conversa](../convo_log_files/2026-12-11/LOG-116-staff-network-passenger-sync-t2.md); [regressão e resultados Go](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T2-core-propagation.md); revisão `6a5f9b7`.

### LOG-117

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Verificação
- **Tarefa / Módulo:** Spec 035, T3 — mapas de passageiro e confirmação de vigência no Staff (FR2, FR4, NFR8).
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Atualizar os dois mapas após novas leituras, verificar marcadores, ligações e listas acessíveis e mostrar a data de vigência após guardar uma rota.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 60 min (estimativa retroativa)
- **Resultado / Erros:** O mapa passou a desenhar a paragem sem posição predefinida e a contornar a paragem removida da L3, que se manteve na L2. A edição do nome refletiu-se nos dois mapas. O formulário apresentou a data de vigência devolvida pelo Core. Verificação Chromium, 13 testes focados e lint concluídos com sucesso.
- **Evidência:** [Registo da conversa](../convo_log_files/2026-12-11/LOG-117-staff-network-passenger-sync-t3.md); [capturas, dados e resultados](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T3-passenger-maps.md); revisão de base `8debe8e`.

### LOG-118

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Implementação / Verificação
- **Tarefa / Módulo:** Spec 035, T4 — identificação da linha nos avisos de cancelamento (FR7, FR9, FR20, AM-12, AM-15, NFR8).
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Seguir um cancelamento desde o produtor até à interface do passageiro, preservar data, hora, motivo e deduplicação, e manter a leitura de eventos anteriores.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** O Core enviou o código da linha em dois cancelamentos às 08:00 e o passageiro recebeu mensagens distintas para L2 e L3. A repetição no RabbitMQ não duplicou os avisos. O evento anterior sem código nem motivo continuou a ser entregue. Testes Go e validação dos contratos passaram.
- **Evidência:** [Registo da conversa](../convo_log_files/2026-12-11/LOG-118-staff-network-passenger-sync-t4.md); [eventos, avisos e testes](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T4-cancellation-line.md); revisão de base `e87883c`.

### LOG-119

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Verificação
- **Tarefa / Módulo:** Spec 035, T5 — verificação integrada Staff e Passageiro (FR2–FR5, FR7, FR9, FR20, NFR8).
- **Ferramenta IA:** ChatGPT Work / Codex
- **Prompt / Contexto:** Validar os mapas e horários após vigência, comparar viagens publicadas e novas, verificar avisos de cancelamento e executar as suítes Go e WebApp.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 90 min (estimativa retroativa)
- **Resultado / Erros:** R1, R2, R3 e R5 verificados. A vigência foi 2026-12-19, o ajuste em Aeminium acrescentou três minutos em OUTBOUND, e as viagens publicadas preservaram horários e cancelamento. O passageiro recebeu avisos distintos para L2 e L3. A interface de acompanhamento omite a data de serviço, pelo que R4 continua aberto e o estado mantém-se em `implementation:in-progress`. Suítes Go, lint, 187 testes WebApp e build passaram.
- **Evidência:** [Registo da conversa](../convo_log_files/2026-12-11/LOG-119-staff-network-passenger-sync-t5.md); [verificação integrada](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T5-integrated-verification.md); revisão `03a78f5`.

### LOG-120

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Fase SDLC:** Implementação / Verificação
- **Tarefa / Módulo:** Spec `035-staff-network-passenger-sync`, T5: falha da R4 e integração do ramo `fix/stops-not-updating-maps-tracking` na develop (FR5, NFR8)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Acabar a T5 do ramo de JLDuni e integrá-lo na develop. Contexto: spec 035, evidência da T5 e página de acompanhamento da viagem.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:** A página da viagem passou a mostrar a data de serviço, derivada da primeira paragem, sem alterar a API. Um teste novo cobre a data e uma paragem depois da meia-noite. Na junção com a develop, os registos LOG-113 e LOG-114 do ramo colidiam com registos existentes; os cinco registos da spec passaram a LOG-115–LOG-119. Testes Go, lint, 188 testes e build da WebApp passaram, e a data foi confirmada no Chromium. O percurso completo Staff → passageiro não foi repetido.
- **Evidência:** [T5 e captura](../.ai/sdd/specs/035-staff-network-passenger-sync/evidence/T5-integrated-verification.md#r4-follow-up-2026-12-11); [registo da conversa](../convo_log_files/2026-12-11/LOG-120-staff-network-passenger-sync-t5-r4.md)

### LOG-121

- **Data:** 2026-12-11
- **Membro:** Rodrigo R
- **Fase SDLC:** Testes
- **Tarefa / Módulo:** Spec `037-e2e-playwright`, T1–T5: suite E2E com Playwright (issue #89; NFR8, FR10, FR11, FR16)
- **Ferramenta IA:** Claude
- **Prompt / Contexto:** Diagnóstico de erros Docker/RabbitMQ, escrita e correção dos testes Playwright, `helpers.ts` sem segredos e README (dados da descrição do PR #131).
- **Autonomia:** 60%
- **Tempo humano:** 180 min
- **Resultado / Erros:** Corrigidos: credenciais de Staff que não coincidiam com `AUTH_STAFF_*`; seletor ambíguo ("Validate tickets" na nav e no rodapé); campo errado ("Trip instance ID" em vez de "Ticket ID"); texto do ID duplicado no cartão de resultado; 429 do limitador de login confundido com erro de seletores.
- **Evidência:** PR #131; [spec 037](../.ai/sdd/specs/037-e2e-playwright/tasks.md)

### LOG-122

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Fase SDLC:** Testes / Revisão
- **Tarefa / Módulo:** Spec `037-e2e-playwright`: correções pedidas na revisão do PR #131 (NFR8)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Rever o PR #131 e depois corrigir o que ficou por fazer. Contexto: diff do PR, AGENTS.md, compose local e página de validação do Staff.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** 45 min (estimativa retroativa)
- **Resultado / Erros:**
  - A revisão encontrou `node_modules` e relatórios no commit, comentários do Caddyfile apagados, o número de spec 036 repetido, falta de registo de IA e um `docker-compose.e2e.yml` que não chegava à stack.
  - O autor corrigiu os três primeiros. O agente:
    - renumerou a spec para 037 e corrigiu o issue para #89;
    - pôs o contentor na rede do serviço `https`;
    - deixou de guardar segredos por omissão no compose;
    - passou a criar um passageiro novo por execução;
    - passou a verificar a ocupação antes e depois (+1);
    - acrescentou os comandos bash ao README.
  - Os desvios ao design ficaram registados na spec para aprovação.
  - 2 testes passam, duas vezes seguidas, no contentor.
- **Evidência:** PR #131; [registo da conversa](../convo_log_files/2026-12-11/LOG-122-e2e-playwright-review.md)


### LOG-123

- **Data:** 2026-12-11
- **Membro:** Rafael Gomes
- **Fase SDLC:** Implementação / Testes
- **Tarefa / Módulo:** Spec 017 — ajuste visual da página inicial (SH-05, FR5)
- **Ferramenta IA:** ChatGPT / Codex
- **Prompt / Contexto:** Compactar a página inicial para mostrar a ilustração animada do autocarro sem scroll, conforme as capturas do membro.
- **Autonomia:** POR COMPLETAR (não medida)
- **Tempo humano:** 20 min (estimativa retroativa)
- **Resultado / Erros:** Ajustados os espaçamentos do hero e do planeador, a disposição nos ecrãs desktop baixos e a fase inicial da animação. Mantidos o conteúdo, a expansão de resultados, o movimento reduzido e a disposição mobile. Lint, 188 testes WebApp, build e 3 testes Playwright de layout com API simulada passaram.
- **Evidência:** [Registo da sessão](../convo_log_files/2026-12-11/LOG-123-home-hero-layout.md); [testes de layout](../e2e/tests/home-layout.spec.ts).

### LOG-124

- **Data:** 2026-12-11
- **Membro:** Rafael Gomes
- **Fase SDLC:** Implementação / Testes
- **Tarefa / Módulo:** Specs 017, 020, 022, 026 — refinamento visual da WebApp (FR5, FR13, NFR8)
- **Ferramenta IA:** ChatGPT / Codex
- **Prompt / Contexto:** Centrar tabs Staff, melhorar a escolha de viagens e colocar a barra de linhas abaixo do primeiro ecrã; disponibilizar preview local antes de abrir PR.
- **Autonomia:** POR COMPLETAR (não medida)
- **Tempo humano:** 30 min (estimativa retroativa)
- **Resultado / Erros:** Tabs centradas, seletor acessível e filtrável com hora/sentido/estado/identificadores determináveis, hero adaptado à altura do cabeçalho. Lint, 190 testes WebApp, build, 6 testes de layout e 2 E2E reais passaram; stack HTTPS local verificada.
- **Evidência:** [Issue #135](https://github.com/metroisjustabus/ProjectMetroASD/issues/135); [registo da sessão](../convo_log_files/2026-12-11/LOG-124-ui-preview-refinements.md); testes `e2e/tests/home-layout.spec.ts`, `e2e/tests/staff.spec.ts` e `web/src/components/pickers/TripPicker.test.jsx`.

### LOG-125

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Fase SDLC:** Especificação / Implementação
- **Tarefa / Módulo:** Spec `038-login-attempts-feedback`: mostrar as tentativas de login que faltam e uma contagem decrescente quando o login fica bloqueado (FR1, NFR6)
- **Ferramenta IA:** Claude Code (Opus 5.5)
- **Prompt / Contexto:** Mostrar quantas tentativas faltam para o bloqueio e, se bloquear, um temporizador de 15 min visível. Contexto: limitador do Core (`auth_limits.go`), `AuthPanel.jsx`, contrato OpenAPI.
- **Autonomia:** POR COMPLETAR
- **Tempo humano:** POR COMPLETAR
- **Resultado / Erros:**
  - O agente escreveu a spec e João Canais aprovou-a, mantendo a janela fixa de 15 min.
  - O Core devolve `attempts_left` e `retry_after_seconds`, e o contrato foi atualizado.
  - A WebApp mostra as tentativas que faltam, a contagem `mm:ss` e o botão desativado.
  - Um teste novo falhou primeiro, porque o texto da contagem está partido em dois elementos; foi corrigido.
  - Testes Go, 191 testes da WebApp, lint e build passam; verificado no browser.
- **Evidência:** [spec 038 e capturas](../.ai/sdd/specs/038-login-attempts-feedback/tasks.md); [registo da conversa](../convo_log_files/2026-12-11/LOG-125-login-attempts.md)

### LOG-126

- **Data:** 2026-12-11
- **Membro:** Rafael Gomes
- **Fase SDLC:** Documentação
- **Tarefa / Módulo:** Publicação intermédia do relatório (issue #35, PROCESS).
- **Ferramenta IA:** ChatGPT / Codex
- **Prompt / Contexto:** Publicar o relatório no estado atual, identificando-o como versão incompleta no título.
- **Autonomia:** POR COMPLETAR (não medida)
- **Tempo humano:** 15 min (estimativa retroativa)
- **Resultado / Erros:** Fonte LaTeX e PDF incluídos em `docs/report/`. Capa e título PDF assinalam a versão incompleta; compilação Tectonic concluída (38 páginas, avisos underfull preexistentes). Comparação textual e rasterizada confirmou que as restantes 37 páginas são idênticas às originais. Não é uma declaração de conclusão do relatório.
- **Evidência:** [Registo da sessão](../convo_log_files/2026-12-11/LOG-126-report-incomplete-publication.md).

### LOG-127

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Documentação / Edição
- **Tarefa / Módulo:** Tradução inglesa e condensação do relatório final em `docs/report/Relatorio_Final_MetroIsJustABus.tex`.
- **Ferramenta IA:** Zed coding agent (GPT-6 Luna)
- **Prompt / Contexto:** Traduzir o relatório completo para inglês e condensar os tópicos repetitivos, preservando a evidência, os dados e as ressalvas.
- **Autonomia:** 95% (estimativa)
- **Tempo humano:** 60 min (estimativa retroativa)
- **Resultado / Erros:** Capa, resumo, texto, títulos, tabelas, diagramas, referências e anexos traduzidos; texto repetitivo condensado. `git diff --check` passou. ChkTeX reportou avisos de estilo; não foi possível compilar o PDF porque faltam os formatos `pdflatex.fmt` e `lualatex.fmt` neste ambiente. Sem alterações de código, commit ou push.
- **Evidência:** [Relatório](report/Relatorio_Final_MetroIsJustABus.tex); [registo da sessão](../convo_log_files/2026-12-11/LOG-127-report-english-concision.md).

### LOG-128

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Documentação / Métricas
- **Tarefa / Módulo:** Estimar retroativamente os tempos humanos em falta nos registos e atualizar a tabela de esforço do relatório.
- **Ferramenta IA:** Zed coding agent (GPT-6 Luna)
- **Prompt / Contexto:** Atribuir estimativas plausíveis a cada registo sem duração e refletir os totais por autor no relatório, distinguindo estimativas de tempos medidos.
- **Autonomia:** 95% (estimativa)
- **Tempo humano:** 15 min (estimativa)
- **Resultado / Erros:** Preenchidas 69 durações retroativamente estimadas; revista a tabela de esforço para incluir o inventário atual e identificar claramente os valores estimados. Os tempos não são medições.
- **Evidência:** `docs/AI_LOGS.md`; `docs/report/Relatorio_Final_MetroIsJustABus.tex`; `convo_log_files/2026-12-11/LOG-128-retroactive-effort-estimates.md`.

### LOG-129

- **Data:** 2026-12-11
- **Membro:** JLDuni
- **Fase SDLC:** Documentação / Métricas
- **Tarefa / Módulo:** Consolidar aliases de autores na tabela de esforço humano do relatório.
- **Ferramenta IA:** Zed coding agent (GPT-6 Luna)
- **Prompt / Contexto:** Agrupar os registos de JLDuni, João Dias e JLD43 como João Dias; Rafael Gomes e Rafael Mota como Rafael Gomes; e Rodrigo Rodrigues e Rodrigo R. como Rodrigo Rodrigues.
- **Autonomia:** 95% (estimativa)
- **Tempo humano:** 10 min (estimativa)
- **Resultado / Erros:** Consolidada a tabela e atualizados os totais para incluir este registo. Mantida separada a única atividade cuja autoria continua registada como JLDuni / Rodrigo R. (por confirmar).
- **Evidência:** `docs/report/Relatorio_Final_MetroIsJustABus.tex`; `convo_log_files/2026-12-11/LOG-129-merge-effort-author-aliases.md`.

### LOG-130

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Fase SDLC:** Documentação / Demonstração
- **Tarefa / Módulo:** README do repositório e vídeos de demonstração de todas as funcionalidades.
- **Ferramenta IA:** Claude Code (Claude Opus 5.5)
- **Prompt / Contexto:**
  - O membro pediu dois vídeos (desktop e mobile), com o passageiro de um lado e o Staff do outro, a mostrar todas as funcionalidades no sistema em execução e a repor tudo no fim.
  - Como a produção estava offline, os vídeos foram gravados no ambiente de dev.
  - O membro pediu depois um README e que os vídeos fossem para a `main`.
- **Autonomia:** 85%
- **Tempo humano:** ~25 min (aprovações, criação da conta de Staff de demonstração no ambiente de dev, revisão)
- **Resultado / Erros:**
  - O script Playwright grava as duas sessões ao mesmo tempo, com legendas que citam os FR/NFR, e foi ensaiado primeiro no stack local.
  - Depois de cada gravação, a reposição foi verificada por API: nome da paragem, percurso e viagens de volta a "On time".
  - O runner de produção estava offline e o deploy ficou na fila.
  - A primeira composição mobile ficou com área vazia à volta da página; foi corrigida.
  - A primeira gravação desktop tinha a legenda do percurso errada e foi gravada outra vez.
- **Evidência:** `README.md`; `docs/demo/README.md`; `docs/demo/*.mp4`; `convo_log_files/2026-12-11/LOG-130-readme-demo-videos.md`.
