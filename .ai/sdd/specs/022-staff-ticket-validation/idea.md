# Validação de bilhetes por QR Code na área Staff

## Fonte

- [Issue #88](https://github.com/metroisjustabus/ProjectMetroASD/issues/88), M3
- FR13, FR14, FR15, FR17, AM-04, AM-05, NFR1–NFR3, NFR6, NFR8
- Responsável: Rafael Gomes
- Prioridade: alta

## Problema

O Ticketing já valida bilhetes idempotentemente e o painel de Staff mostra o histórico e ocupação, mas não existe a ação de validar usando um QR ou ID manual.

## Resultado pretendido

Staff escolhe uma viagem datada, lê o QR do passageiro ou introduz o ID, confirma a validação, vê o resultado e a ocupação atualizada. O servidor garante o desconto e a deduplicação.

## Dependências

- #87: formato do QR com o identificador do bilhete.
- #29/#51: API POST /api/validations e resultados.
- #25/#71: área Staff e ocupação; #33/#52: cálculo transacional.
- #20/#73: sessão/CSRF e proxy Core-Ticketing.

## Questões

A interface deve usar a sessão Core existente, sem expor JWT/segredos ao browser. O contrato de encaminhamento e o ciclo de retry são definidos no plano.
