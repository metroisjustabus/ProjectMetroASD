# LOG-120 — Spec 035, T5: data de serviço e integração

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

> Redação revista; não é uma transcrição literal (ver LOG-083). O pedido exato está em
> `.ai/sdd/specs/035-staff-network-passenger-sync/prompt-log.md`.

## Pedido

Acabar a T5 do ramo `fix/stops-not-updating-maps-tracking` e integrá-lo na develop.

## O que o agente fez

1. Leu a evidência da T5: a R4 falhava porque a página da viagem não mostrava a data.
2. Mostrou a data de serviço na página, com um teste novo.
3. Juntou a develop ao ramo e renumerou os registos de IA da spec, que colidiam.
4. Correu os testes Go, o lint, os testes e o build da WebApp e confirmou a data no browser.
