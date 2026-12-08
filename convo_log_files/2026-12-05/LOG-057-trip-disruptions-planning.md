# LOG-057 — Cancelamentos e desvios de viagens

- **Data** — 2026-12-05
- **Membro** — Rafael Gomes
- **Fase SDLC** — Planeamento, implementação e testes
- **Tarefa** — Tarefa 21, issue #22, spec 012
- **Ferramenta de IA** — ChatGPT Work / Codex
- **Autonomia** — 75% (estimativa de Rafael)
- **Tempo humano** — 60 min (estimativa de Rafael)

## Contexto e resultado

- Rafael autorizou a preparação da #22 depois de rever o estado das suas issues.
- O Codex cruzou os critérios da issue com FR7, FR8, AM-09, AM-11 e MI-04. O Core do #56 já guarda o estado e a linha de desvio na instância. A tabela de ocorrências ainda precisa de uma migração. A #26 propõe a identificação da paragem por ocorrência e uma regra compatível com viagens canceladas ou desviadas.
- A spec 012 está em `plan:draft`. O plano propõe começar por uma viagem, refletir a ocorrência na consulta pública e conservar o histórico. Ficam para validação a expansão por linha, paragem e período, a representação do segmento desviado e a resolução de uma ocorrência quando também existe atraso.
- Rafael aprovou começar por viagem e distinguir resolução da ocorrência de retoma da viagem. A expansão para linha, paragem e período fica para um incremento seguinte, com o âmbito final a confirmar pela equipa. O plano passou por `plan:approved` e a spec avançou para `requirements:draft`. O rascunho distingue a viagem que continua suprimida da retoma confirmada pelo staff, com ou sem atraso.
- Rafael aprovou o avanço para o desenho. A spec passou por `requirements:approved` e avançou para `design:draft`. O desenho propõe guardar qual ocorrência governa a viagem, separar a resolução da confirmação de retoma, registar explicitamente as paragens omitidas num desvio e expor o efeito na consulta da #21.
- Rafael aprovou o desenho. A spec passou por `design:approved` e avançou para `tasks:draft`. A checklist detalha sete tarefas, da integração das bases ao ensaio de cancelamento, consulta pública, resolução e retoma.

## Implementação e validação

- Rafael aprovou a checklist. A spec passou por `tasks:approved` e avançou para `implementation:in-progress`.
- A implementação está na branch local `feature/M3-trip-disruptions`, a partir de `87bd136`. O checkout combina as cópias locais da autenticação da #20 e dos horários da #26 para testar a integração. A migração 0004 acrescentou as ocorrências e preservou contas, viagens e horários existentes.
- O Core disponibiliza registo, resolução e retoma com sessão `STAFF` e CSRF. A consulta pública mostra o histórico e as paragens canceladas ou omitidas, preservando as horas planeadas. A resolução conserva o estado operacional até à retoma confirmada. A retoma reutiliza o cálculo da #26 na mesma transação.
- No ensaio HTTPS, cancelar a partir da terceira paragem alterou só as duas últimas. Resolver manteve o cancelamento. Retomar com seis minutos de atraso produziu estimativas 08:26 e 08:36 e manteve o histórico. Outros testes verificaram desvio, retoma sem atraso, desfecho definitivo, concorrência, rollback e rejeição de acessos sem sessão, sem papel adequado ou sem CSRF.
- Os testes locais, incluindo a execução com deteção de condições de corrida, o `go vet`, a verificação do OpenAPI e o build do Core passaram. Ficam pendentes a apresentação no live tracking, os eventos para notificações e a evidência do PR e do CI. A branch está local.

- Em 2026-12-06, a suite do Core voltou a passar com deteção de condições de corrida. Num ensaio HTTP com horários numa base temporária, a API rejeitou a criação de ocorrências sem sessão, sem o papel de staff ou sem CSRF. Passaram o cancelamento parcial, a resolução sem retoma imediata, a retoma com atraso e histórico preservado e o desvio em que uma paragem foi marcada como não servida.

## Referências

- [Issue #22](https://github.com/metroisjustabus/ProjectMetroASD/issues/22)
- [Plano da spec 012](../../.ai/sdd/specs/012-trip-disruptions/plan.md)
- [Requisitos da spec 012](../../.ai/sdd/specs/012-trip-disruptions/requirements.md)
- [Desenho da spec 012](../../.ai/sdd/specs/012-trip-disruptions/design.md)
- [Tarefas da spec 012](../../.ai/sdd/specs/012-trip-disruptions/tasks.md)
- Desenho da spec 011 em `.ai/sdd/specs/011-trip-delay-recalculation/design.md`, na branch da [issue #26](https://github.com/metroisjustabus/ProjectMetroASD/issues/26).

## Ensaio de integração para revisão

A projeção utilizada pelo tracking passou a ler a ocorrência operacional na mesma consulta de SQLite. Em Chromium, um cancelamento parcial manteve as duas primeiras paragens, a resolução manteve o cancelamento e a retoma atualizou as duas últimas estimativas para 08:26/08:36. O desvio indicou a linha de destino, omitiu a paragem escolhida e preservou o histórico. Passaram os testes do Core com deteção de corridas, lint, os 71 testes e o build da WebApp.
