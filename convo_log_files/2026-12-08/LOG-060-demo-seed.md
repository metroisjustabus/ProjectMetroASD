# LOG-060 — Horário completo e dados de demonstração

## Prompt

> alimenta a base de dados imenso com um script onde metas os horarios como esta no que nos tiramos, ao maximo para podremos ver isto a funcionar

## Decisões do membro (equivalem à aprovação da spec 018 até `tasks:approved`)

- Horários: "No seed do Core (Recommended)".
- Script de demo: "Cenários do dia D, Ocupação, Passageiro com bilhetes".
- Janela: "Manter D−1…D+7 (Recommended)".

## Resultado

- `SeedStopSchedules` no Core; testes de minutos (L1, L2, L3, ida e volta), hora de verão e idempotência.
- `deploy/seed-demo.py` corrido para 2026-12-08 e 2026-12-09 e repetido sem duplicar dados.
- Caddy: `/ticketing/api/occupancy` encaminhado para o Ticketing.
- Capturas no Chrome: pesquisa República → Lousã - Estação, viagem cancelada, faixa de estado das linhas.

## Seguimento

> corre esse script

> Where are you going today? mas isto ja devia mostrar algo, integra para mostrar

- Script corrido para 08/12 e 09/12 (limite de logins por IP atingido numa repetição; Core local reiniciado).
- Planeador com rota por omissão, pesquisa imediata, chegada, duração, estado e passagem ao dia seguinte (SH-15).

> mete tambem o filtro da hora no primeiro

- Campo "Leave at" no planeador (SH-16), com testes e captura no Chrome.

> mas depois na pesquisa mostra o mais proximo da hora

- "Leave at" preenchido com a hora atual; a lista começa na partida mais próxima dessa hora.

> o staff inspection aparece mal, corrige tambem

- Link do menu com o estilo dos restantes itens; captura no Chrome com sessão de Staff.
