# LOG-034 — correções da revisão do PR #58

- **Data:** 2026-12-08
- **Membro:** Sofia Saraiva
- **Ferramenta:** Claude Code (Opus 5.5)

A mesma revisão afetou o PR #60 (issue #28); essa parte está em
`convo_log_files/2026-12-08/LOG-036-review-fixes.md`.

## Prompts (texto integral)

1. > got this feedback on issue 31, first see if you agree:

   (colou a revisão de J0aoCanais com 4 pontos)
2. > No business flow publishes events yet explaint this, also what does the team need to agree on that we put in agents md~
3. > fix point 1 on #31 and #28
4. > commit and push

## Comentários lidos (revisão de J0aoCanais, pedido de alterações)

1. **Grave:** no Core, `StopIDs` e `SkippedStopIDs` são `[]string` sem inicialização; um slice nil
   é serializado como `null`. O Notification rejeita `null` como inválido, o evento vai para a DLQ
   sem retry e ninguém é notificado.
2. **Nota:** nenhum fluxo de negócio chama os publishers; enquanto o Core não publicar, o sistema
   de notificações nunca gera notificações. Tem de ficar numa tarefa com responsável.
3. **Processo:** a regra 3.2 do AGENTS.md foi alterada por uma só pessoa; a equipa tem de a
   confirmar.
4. **Frontend:** a web ainda não chega ao Notification (falta proxy `/notification` e cliente).

## Resposta / o que foi feito

- O agente confirmou o ponto 1 no código (payloads do Core, contratos que exigem arrays e
  validação do Notification) e concordou com os quatro pontos.
- Explicou o ponto 2 (os publishers existem, mas o Core ainda não tem código de perturbações; é
  trabalho do Rafa, tarefas 20–22) e o ponto 3 (a equipa tem de aceitar que a Web App chama o
  Notification por REST; a frase devia cobrir também a leitura de notificações e passar a «agreed
  by the team»). Os pontos 2, 3 e 4 ficam para a equipa e para a issue #62.
- **Ponto 1 no Core (PR #58):** `NewEnvelope` substitui `stop_ids` e `skipped_stop_ids` nil por
  `[]` nos quatro tipos de perturbação, por valor e por ponteiro, sem alterar o payload de quem
  chama. Teste novo com 8 casos; falha sem a correção. `gofmt`, `go vet` e `go test -race` do Core
  verdes (Docker, `golang:1.23`). Commit `45b70ee`.

## Problemas

- O primeiro commit foi bloqueado porque o pedido era só «fix»; o agente parou, explicou e só fez
  commit depois de «commit and push».
- `gofmt` acusou o alinhamento da tabela do teste; corrigido com `gofmt -w`.
- O Docker Desktop não estava a correr; o agente arrancou-o para os testes.
