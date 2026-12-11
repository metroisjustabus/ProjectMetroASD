# Análise de segurança e teste de carga

Evidência da [issue #92](https://github.com/metroisjustabus/ProjectMetroASD/issues/92)
(spec `031-security-load-tests`, NFR3, NFR8, MI-08). Executado a 2026-12-10 sobre a `develop` em
`72531f6`, numa máquina local (Windows 11, Docker Desktop 29.9.3).

> **Atualização (2026-12-11):** os achados desta página foram completados com uma revisão mais funda,
> que encontrou e corrigiu oito problemas: ver [seguranca.md](seguranca.md). Depois das correções, os
> dois testes k6 foram repetidos por outro membro da equipa (macOS), com o mesmo resultado: 1 × `201`
> e 19 × `200` em cada um, 1 bilhete, 1 validação e viagens 10 → 9.

## 1. Análise estática de segurança

Ambas as ferramentas correm em Docker; nada é instalado na máquina.

### Ferramentas

| Ferramenta | Versão | Alvo |
|---|---|---|
| gosec | v2.21.4 (instalado com `go install` em `golang:1.23`) | `services/core`, `services/ticketing`, `services/notification` |
| npm audit | npm 10.8.2, Node 20.20.2 (`node:20`) | `web/` (`package-lock.json`) |

### Comandos

```sh
docker run --rm -v "$PWD/services:/src:ro" -v gomodcache:/go/pkg/mod golang:1.23 sh -c '
  go install github.com/securego/gosec/v2/cmd/gosec@v2.21.4
  for s in core ticketing notification; do cp -r /src/$s /w-$s; cd /w-$s; gosec -quiet -exclude-dir=migrations ./...; done'

docker run --rm -v "$PWD/web:/src:ro" node:20 bash -c 'cp -r /src /w && cd /w && npm audit; npm audit --omit=dev'
```

### gosec: 12 achados, nenhum a corrigir

| Regra | Severidade | Onde | Impacto | Decisão |
|---|---|---|---|---|
| G104 (erro ignorado) × 11 | Baixa | Core: `store/store.go:43,125`, `events/publisher.go:162,166,170`, `api/ticketing.go:262`. Ticketing: `store/db.go:48`, `events/publisher.go:159,163,167`. Notification: `store/db.go:47` | Todos são `Close()` de uma ligação, canal, corpo ou `rows` num caminho que já está a tratar outro erro. Ignorar o erro do `Close()` não muda o resultado nem esconde a falha original, que é devolvida. | Aceite, sem alteração |
| G202 (SQL por concatenação) × 1 | Média | Notification `store/notifications.go:112` (`MarkSent`) | A concatenação só acrescenta marcadores `?` (um por ID); os valores são sempre parâmetros ligados (`args...`). Não há entrada do utilizador no texto SQL, logo não há injeção de SQL. | Falso positivo, sem alteração |

### npm audit: 0 vulnerabilidades em produção

`npm audit --omit=dev`: **0 vulnerabilidades**. As dependências que chegam à imagem não têm
vulnerabilidades conhecidas.

`npm audit` (com dependências de desenvolvimento): 8 vulnerabilidades, todas em ferramentas de
teste e build.

| Pacote | Severidade | Direta? | Origem | Correção disponível |
|---|---|---|---|---|
| vitest | Crítica | Sim | Servidor da UI do Vitest; `@vitest/mocker` | Vitest 4 (versão major) |
| tinypool | Crítica | Não (vitest) | Prototype pollution nas opções do worker | Vitest 4 |
| cross-spawn | Crítica | Não | Injeção de comandos no Windows com ficheiros batch | `npm audit fix` |
| vite | Alta | Sim | Servidor de desenvolvimento (path traversal, `launch-editor`) | Vite 8 (versão major) |
| esbuild | Moderada | Não (vite) | Servidor de desenvolvimento aceita pedidos de qualquer site | Vite 8 |
| @vitest/mocker, vite-node | Moderada | Não (vitest) | Ver vitest | Vitest 4 |
| minimatch | Baixa | Não | Cache partilhada de padrões | `npm audit fix` |

**Decisão: aceite e documentado.** Os pacotes só correm na máquina de quem desenvolve e no CI, não
estão na imagem publicada (o `Dockerfile` serve o build estático) e os riscos dependem de servidores
de desenvolvimento expostos. A correção pede atualizações major do Vite e do Vitest, um risco na
véspera da entrega. Fica como trabalho futuro.

## 2. Teste de carga com k6

### O que se testa

O mesmo pedido enviado por 20 utilizadores virtuais ao mesmo tempo, com a mesma sessão, a mesma
`Idempotency-Key` e o mesmo payload, como num duplo clique ou num reenvio automático. Os pedidos
seguem o caminho real da WebApp: Caddy (HTTPS) → Core (sessão e CSRF) → Ticketing.

| Teste | Script | Pedido |
|---|---|---|
| Compra (SL-02, AM-04) | `deploy/k6/purchase.js` | `POST /api/ticketing/tickets`, passageiro, bilhete T1 |
| Validação (SL-03, AM-05, AM-12) | `deploy/k6/validation.js` | `POST /api/ticketing/validations`, staff, pack T2 (10 viagens) numa viagem de hoje |

### Resultados (k6 v0.57.0)

| | Compra | Validação |
|---|---|---|
| Pedidos simultâneos | 20 | 20 |
| Respostas | 1 × `201`, 19 × `200` | 1 × `201`, 19 × `200` |
| Erros (`4xx`/`5xx`) | 0 | 0 |
| IDs distintos devolvidos | 1 (o mesmo bilhete) | 1 (a mesma validação, `ACCEPTED`) |
| Efeito visto pela API | carteira com 1 bilhete | viagens 10 → 9; ocupação 0 → 1; histórico com 1 validação |
| Base de dados do Ticketing | 1 linha em `purchase_requests` com a chave; 1 bilhete do passageiro | 1 linha em `ticket_validations` com a chave e para o bilhete; `remaining_journeys = 9` |
| Tempo de resposta (min / p50 / p95 / máx) | 10 / 45 / 445 / 544 ms | 16 / 51 / 296 / 348 ms |
| Checks do k6 | 41/41 | 43/43 |

O primeiro pedido a chegar cria o efeito (`201`); os outros 19 recebem o resultado original (`200`)
sem segundo efeito, como pede o AGENTS.md §4. Os tempos mais altos são dos pedidos que esperaram
pela transação do primeiro (SQLite com `_txlock=immediate`).

### Controlo negativo

Para provar que o teste apanharia uma idempotência partida, a compra foi repetida com uma chave
**diferente** por pedido (`KEY_MODE=distinct`): 20 × `201`, 20 bilhetes distintos, 20 bilhetes na
base de dados. O teste distingue os dois casos.

### Como reproduzir

Credenciais: nenhuma no repositório. A conta de staff vem de `deploy/.env` (não versionado,
`AUTH_STAFF_EMAIL` e `AUTH_STAFF_PASSWORD`); o passageiro é criado pelo script com email e
palavra-passe aleatórios.

```sh
cp deploy/.env.example deploy/.env    # preencher JWT_SECRET (openssl rand -hex 32) e a conta de staff
docker compose --env-file deploy/.env -f deploy/docker-compose.local.yml up --build -d --wait
sh deploy/k6/run.sh deploy/.env                    # compra e validação
KEY_MODE=distinct sh deploy/k6/run.sh deploy/.env  # controlo negativo
```

`run.sh` corre o k6 em Docker (`grafana/k6:0.57.0`) na rede do contentor do Caddy, para usar
`https://localhost:8443`, a origem aceite no login. No fim, conta as linhas na base de dados do
Ticketing (só `SELECT`).

## 3. Limitações

- Uma só máquina, a stack local e 20 pedidos por teste: escala de demonstração (MI-08). Não mede
  capacidade máxima nem comportamento em produção.
- Os tempos incluem a máquina local e o TLS do Caddy; servem para comparar, não como SLA.
- O certificado local é autoassinado (`tls internal`); o k6 ignora a verificação TLS só neste
  teste.
- A validação usa uma viagem `NORMAL` do dia atual gerada pelo seed do Core.
- Cada execução regista dois passageiros novos. O Core aceita 5 registos por IP a cada 15 minutos
  (spec 010), por isso uma terceira execução seguida recebe `429 Too many attempts`. Isto confirmou
  o limite de registos durante o ensaio. Para repetir, esperar 15 minutos ou reiniciar o contentor do
  Core (o contador está em memória).
- Nesta máquina, um RabbitMQ novo não arranca (`.erlang.cookie: eacces`); o teste usou o volume de
  RabbitMQ de um compose local anterior (`-p metro62`). Não afeta os resultados: a compra e a
  validação não dependem do broker.
- O gosec e o npm audit cobrem padrões conhecidos no código e vulnerabilidades publicadas; não
  substituem uma revisão de segurança manual nem testes de intrusão.
