# LOG-058 — Pesquisa por origem e destino no Live Tracking

- **Membro** — Rafael Gomes
- **Fase** — Implementação e testes de FR5
- **Ferramenta** — ChatGPT Work / Codex
- **Autonomia da IA e tempo humano** — 80% de autonomia e 30 min de trabalho humano (estimativas de Rafael).

## O que foi pedido

Rafael pediu para substituir a escolha da linha por paragem de origem, destino e data. Assim, o passageiro pode procurar uma viagem sem conhecer previamente a rede.

## O que mudou

A WebApp mostra as partidas diretas e a hora prevista na origem. A linha aparece no resultado. O Core só devolve partidas da data escolhida cuja viagem serve a origem e depois o destino. Ao escolher uma partida, o passageiro abre o Live Tracking dessa viagem. Ao regressar, os três campos mantêm-se.

## O que foi verificado

No Chromium, **Casa do Sal → Açude** mostrou a partida de demonstração das **08:02** e abriu a viagem certa. O sentido inverso na demonstração devolveu uma lista vazia. Também passaram 78 testes da WebApp, lint, build, vet e os testes do Core com deteção de corridas.
