# Tarefas — CI seguido de deploy em Dev

- [x] Publicar a imagem do CI pelo SHA em pushes a `develop` e `main`. Publicar `latest` em `main`. (CD-01, CD-02)
- [x] Ligar o CD reutilizável a `build-and-verify` e remover os triggers autónomos do CD. (CD-01, CD-02)
- [x] Alinhar a referência da imagem no Compose e esperar pelo health check no runner de Dev. (CD-02, CD-03)
- [x] Verificar a sintaxe, o comportamento por evento e a configuração do Compose. Registar o que fica para validar no GitHub Actions. (CD-01 a CD-03)

Rafael autorizou a implementação da sequência explicada na conversa em 2026-12-08. A autorização abrange as alterações ao CI, ao CD e ao Compose de Dev identificadas nesse desenho.

## Evidência

- `actionlint` passou nos dois workflows.
- A verificação local confirmou os cenários de PR, push a `develop` com sucesso e com falha, e push a `main`. A simulação dos comandos de publicação confirmou que só `main` publica `latest`.
- `docker compose config --images` devolveu a imagem do CI com o SHA fornecido e rejeitou uma tag vazia. A simulação do deploy propagou falhas de pull e de arranque ou health check.
- A publicação no GHCR e a execução na VM serão verificadas na primeira execução real após a integração em `develop`.
