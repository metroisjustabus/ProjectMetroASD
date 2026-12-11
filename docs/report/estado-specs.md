# Estado das specs SDD

Lista final das specs em `.ai/sdd/specs/`, com o estado do `.status` e as ligações às evidências.
Revisão da [issue #94](https://github.com/metroisjustabus/ProjectMetroASD/issues/94), feita sobre a
`develop` em `72531f6` (2026-12-10) e atualizada em `8ccf315` (2026-12-11). O autor é quem criou a spec. Os PRs são os merges na `develop`
que alteraram a spec.

## Resumo

| Estado | Specs |
|---|---:|
| `implementation:done` | 41 |
| `implementation:in-progress` | 4 |
| `plan:draft` | 1 |
| Modelo (`000`, não se implementa) | 1 |
| **Total** | **47** |

Nenhuma spec está em `review:done`. Esse estado fica para uma revisão humana independente.

## Lista

| Spec | Autor | Estado | PRs | Notas |
|---|---|---|---|---|
| 000-feature-example | Rodrigo R | `idea:exploring` | #44 | Modelo das specs; não se implementa |
| 001-m2-code-quality | Rafael Gomes | `implementation:done` | #4 | |
| 002-m2-initial-tests | Rafael Gomes | `implementation:done` | #8 | |
| 003-m3-live-tracking-ui | JLDuni | `implementation:done` | #63, #76 | |
| 003-ticketing-purchase-expiry | João Canais | `implementation:done` | #50, #104 | |
| 004-ticketing-validation | João Canais | `implementation:done` | #51, #105 | |
| 005-ticketing-occupancy | João Canais | `implementation:done` | #52, #106 | |
| 006-webapp-ticket-store-wallet | João Canais | `implementation:done` | #53, #107 | |
| 007-ai-metrics-analysis | João Canais | `implementation:in-progress` | #54, #108 | Falta T1 (campos «POR COMPLETAR» respondidos pelos autores) e a revisão de `ai-metrics.md` por outro membro (T4) |
| 008-webapp-design-system | João Canais | `plan:draft` | #64 | O design entrou na `develop` (#64, #65) sem a spec passar de `plan:draft`. Precisa de decisão humana: aprovar as fases ou registar o desvio |
| 009-core-network-read | Rafael Gomes | `implementation:done` | #56 | |
| 009-independent-dockerfiles | Rodrigo R | `implementation:done` | #67, #80 | Fechada na atualização de 2026-12-11; o autor deve confirmar |
| 010-authentication | Rafael Gomes | `implementation:done` | #73 | Fechada nesta revisão (T8) |
| 010-m3-ci-all-services | Sofia Saraiva | `implementation:done` | #57 | Fechada nesta revisão (T6) |
| 011-m3-rabbitmq-events | Sofia Saraiva | `implementation:done` | #58 | Fechada nesta revisão (T7) |
| 011-trip-delay-recalculation | Rafael Gomes | `implementation:in-progress` | #72 | Falta T5: a equipa validar a fonte dos horários de demonstração e a origem da indicação de paragem restante |
| 012-m3-notification-subscriptions | Sofia Saraiva | `implementation:done` | #59 | Fechada nesta revisão (T8). A linha da decisão 8 no AGENTS.md §3.2 está desatualizada (ver abaixo) |
| 012-trip-disruptions | Rafael Gomes | `implementation:done` | #74 | Fechada nesta revisão (T6, T7) |
| 013-m3-notification-matching | Sofia Saraiva | `implementation:done` | #60 | FR9 fora do âmbito até à decisão IN-01 |
| 013-webapp-network-consultation | Rafael Gomes | `implementation:in-progress` | #75 | Falta T3: validar os valores de demonstração com a equipa |
| 014-m3-notification-fault-tolerance | Sofia Saraiva | `implementation:done` | #61 | |
| 015-dev-cicd | Rafael Gomes | `implementation:done` | #66 | |
| 015-m2-docker-compose | Rodrigo R | `implementation:done` | #67 | Fechada na atualização de 2026-12-11; o autor deve confirmar |
| 015-m3-observability | Rodrigo R | `implementation:done` | #68 | |
| 015-webapp-passenger-notifications | Sofia Saraiva | `implementation:done` | #112 | |
| 016-m3-staff-inspection-occupancy | João Canais | `implementation:done` | #71 | |
| 017-webapp-shell-https | João Canais | `implementation:done` | #79 | |
| 018-demo-seed | João Canais | `implementation:done` | #79 | |
| 019-sign-in-return | Rafael Gomes | `implementation:done` | #96 | |
| 020-staff-network-management | Rafael Gomes | `implementation:done` | #99 | |
| 021-wallet-qr | Rafael Gomes | `implementation:done` | #97 | |
| 022-staff-ticket-validation | Rafael Gomes | `implementation:done` | #98 | |
| 023-dev-vm-full-stack | João Canais | `implementation:in-progress` | #109, #110, #115 | O `deploy-dev` passa na VM; falta registar a verificação manual (T5: HTTPS, login, bilhetes, alertas; T7: origem pública do Funnel) |
| 024-ticketing-events | João Canais | `implementation:done` | #111 | |
| 025-webapp-notifications | João Canais | `implementation:done` | #112 | |
| 026-webapp-pickers | João Canais | `implementation:done` | #114 | |
| 027-core-delay-events | João Canais | `implementation:done` | #100 | |
| 028-webapp-staff-disruptions | João Canais | `implementation:done` | #101 | |
| 029-webapp-notification-preferences | João Canais | `implementation:done` | #102 | |
| 030-webapp-planner-occupancy | João Canais | `implementation:done` | #103 | |
| 031-security-load-tests | Sofia Saraiva | `implementation:done` | #118 | Falta confirmar na VM os limites por visitante |
| 032-ticket-validation-mutation | JLDuni | `implementation:done` | #120 | |
| 033-m3-report-docs | Rodrigo R | `implementation:done` | #80 | Fechada na atualização de 2026-12-11. A matriz ainda não liga requisitos a issues e PRs (issue #35) |
| 034-integrated-failure-recovery | JLDuni | `implementation:done` | #119 | |
| 035-staff-network-passenger-sync | JLDuni | `implementation:done` | | Paragens e horários editados pelo Staff refletidos nos mapas, linhas e viagens; falta a revisão final por uma pessoa |
| 036-production-deployment | João Canais | `implementation:done` | #126, #127, #128 | Em produção em `debian.tail19f1b3.ts.net` |
| 037-e2e-playwright | Rodrigo R | `implementation:done` | #131 | Suite E2E (passageiro e Staff); desvios ao design por aprovar |

## CI

O último CI da `develop` antes desta revisão, o run
[48634048978](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48634048978)
(2026-12-10), passou nos 12 jobs: `quality-go`, `tests` e `integration-broker` para core,
ticketing e notification, `quality-web`, `build-and-verify` e `deploy-dev`. O mesmo se confirmou a
2026-12-11 no run
[48809226455](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48809226455), depois dos
PRs #67, #68, #80, #119 e #120.

## Pontos para a equipa

- **Números de spec repetidos:** 003, 009, 010, 011, 012 e 013 são usados por duas specs cada, e o 015
  por quatro. O PR #122, ainda aberto, traz outra spec 031.
  Os nomes completos distinguem-nas; renumerar alteraria referências já publicadas.
- **AGENTS.md §3.2:** diz que a WebApp chama o Notification diretamente («decided by Sofia on
  2026-12-06»). A spec 029 mudou isso: a WebApp chega ao Notification através do Core
  (`docs/architecture.md`). A redação tem de ser acordada pela equipa.
- **FR9 / IN-01:** notificar quem tem bilhetes continua à espera da decisão IN-01.
- **`docs/architecture.md`:** a tabela «Current state» tem data de 2026-12-06 e está
  desatualizada.
- **Specs de outros membros:** os estados de 010-authentication e 012-trip-disruptions foram
  mudados nesta revisão, com base nas evidências acima. Na atualização de 2026-12-11 mudaram também
  009-independent-dockerfiles, 015-m2-docker-compose e 033-m3-report-docs. Os autores devem confirmar
  no PR.
