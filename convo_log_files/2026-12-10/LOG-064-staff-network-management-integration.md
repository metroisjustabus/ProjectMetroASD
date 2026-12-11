# LOG-064 — Integração da gestão de rede, horários e capacidade Staff (Issue #86)

- **Data:** 2026-12-10 (seguimento de 2026-12-09)
- **Membro:** Rafael Gomes
- **Ferramenta:** ChatGPT Work / Codex
- **Fase:** Integração e testes — P7, FR2–FR4, FR15–FR17, NFR1–NFR4, NFR6, NFR8
- **Autonomia de execução técnica:** 100% na execução de código e testes pelo agente; conceção orientada, revisão e aprovações a cargo de Rafael. Autonomia global: 80% (estimativa validada pelo membro).
- **Tempo humano:** 40 min (estimativa de trabalho humano ativo validada pelo membro; não cronometrado).

## Pedidos do membro (redação revista)

- Resolver os conflitos dos quatro PRs do membro com a develop e correr os testes.
- Após validação, integrar os quatro PRs em develop.

## Contributo humano e decisões

Rafael optou por disponibilizar a gestão de rede e horários ao Staff, em vez de limitar as alterações a seed/admin. Aprovou a preservação das viagens materializadas e a integração da capacidade Core/Ticketing, bem como as migrações e o cache propostos. Acompanhou a revisão técnica e autorizou a integração após os testes.

## Contexto da funcionalidade

Em 2026-12-09, Rafael escolheu implementar gestão Staff em vez de depender exclusivamente do seed/admin. Decidiu manter as viagens materializadas e integrar a capacidade por viagem entre Core e Ticketing. Discutiu e aprovou o versionamento dos horários e percursos, a preservação de referências e o cache próprio do Ticketing (spec 020).

## Execução técnica e evidências de 10/12

- Atualização do ramo com a develop (`e93093d`).
- Preservação das rotas e dos eventos de perturbações implementados pelo João, dos contratos Notification e do cliente CSRF partilhado.
- Teste de EventFacts sobre a vista real instance_templates, confirmando a preservação da hora e da linha histórica após alteração administrativa.
- Go vet/test Core, Ticketing e Notification passaram; lint, 154 testes Vitest e build passaram no ramo.
- CI do PR verde; merge em develop após autorização e confirmação de revisão humana pelo membro. Issue fechada.
- No deploy final, o detalhe de uma viagem e o Ticketing devolveram capacidade 80 e ocupação 0/80 para a mesma instância.

## Evidências

- [Issue #86](https://github.com/metroisjustabus/ProjectMetroASD/issues/86)
- [PR #99](https://github.com/metroisjustabus/ProjectMetroASD/pull/99)
- [Commit de integração](https://github.com/metroisjustabus/ProjectMetroASD/commit/546391d8)
- [Merge final](https://github.com/metroisjustabus/ProjectMetroASD/commit/72531f65)
- [Spec 020](../../.ai/sdd/specs/020-staff-network-management/)
- Registo LOG-064 em [AI_LOGS.md](../../docs/AI_LOGS.md); ver [LOG-108](../../docs/AI_LOGS.md#log-108) para os testes e deploy conjuntos.

Este ficheiro complementa o LOG-064 existente; não duplica o registo de implementação.
