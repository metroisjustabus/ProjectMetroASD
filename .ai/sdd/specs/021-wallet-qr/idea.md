# QR Code na carteira de bilhetes

## Fonte

- [Issue #87](https://github.com/metroisjustabus/ProjectMetroASD/issues/87), M3
- FR11, FR13, AM-04, IN-02, MI-09, NFR8
- Responsável: Rafael Gomes
- Prioridade: alta

## Problema

A carteira exibe estado, prazo e viagens restantes, mas não fornece um identificador legível por um leitor QR para a validação Staff.

## Resultado pretendido

Cada bilhete pertencente ao passageiro autenticado apresenta o QR e o identificador em texto. O conteúdo do QR é exatamente o ID real de passenger_tickets, que pode ser usado na API de validação.

## Âmbito

UI da carteira, dependência de geração QR, testes de conteúdo e leitura.

## Fora do âmbito

Alterar a compra, a validade do bilhete, a validação no servidor ou incluir credenciais no QR. A leitura Staff é a #88.
