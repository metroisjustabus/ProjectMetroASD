# Relatório de segurança

Capítulo de segurança do relatório: o que protege a aplicação, o que foi analisado, os problemas
encontrados e corrigidos, e os riscos que ficam. Issue
[#92](https://github.com/metroisjustabus/ProjectMetroASD/issues/92), spec `031-security-load-tests`.

A análise inicial (gosec, npm audit e k6, Sofia Saraiva, 2026-12-10) está em
[testes-seguranca-carga.md](testes-seguranca-carga.md). Esta revisão (João Canais, 2026-12-11)
acrescentou a leitura do código, a pesquisa de vulnerabilidades no código Go e nas imagens, a
pesquisa de segredos no histórico e ataques à aplicação a correr.

## 1. Resumo

| Verificação | Antes | Depois |
|---|---|---|
| Vulnerabilidades conhecidas em código Go que a app usa (govulncheck) | 54 no Core, 54 no Ticketing, 44 no Notification | 0 nos três |
| Vulnerabilidades altas ou críticas nas imagens (trivy) | 57 no Core, 61 no Ticketing, 3 na Web¹ | 0 nas quatro |
| Análise estática (gosec) | 11 avisos baixos e 2 falsos positivos | 11 avisos baixos aceites; os 2 falsos positivos estão justificados no código |
| Dependências entregues ao browser (npm audit) | 0 | 0 |
| Dependências só de desenvolvimento (npm audit) | 8 | 6, aceites (secção 5) |
| Segredos no histórico do Git (gitleaks, 232 commits) | 0 reais | 0 reais |
| Ataques à aplicação (`deploy/security-check.py`) | não existia | 34 em 34 recusados |

¹ A imagem do Notification não foi analisada antes da correção. O gosec v2.21.4 da análise inicial só
assinalava um dos falsos positivos; a v2.30.0 assinala os dois.

Foram encontrados e corrigidos oito problemas (secção 4). O mais grave permitia a qualquer pessoa, sem
conta, impedir o login de todos os utilizadores com 31 pedidos.

As correções estão na `develop` (PRs #118 e #124) e na VM de desenvolvimento desde 2026-12-11.

## 2. O que se protege e de quem

| O que se protege | Ameaça | Proteção principal |
|---|---|---|
| Contas e sessões | Adivinhar passwords, roubar ou fixar sessões | BCrypt, limites de tentativas, cookie `__Host-` |
| Bilhetes e validações | Comprar ou validar em nome de outro, repetir pedidos | Utilizador retirado da sessão, CSRF, idempotência na base de dados |
| Dados de cada passageiro | Ver ou alterar carteira, subscrições e notificações de outro | Filtro pelo utilizador do token em cada consulta |
| Operações de staff | Passageiro a registar atrasos ou a alterar a rede | Papel verificado no servidor em cada rota |
| Serviços internos | Chamar o Ticketing ou o Notification diretamente | Rede interna e token assinado pelo Core |
| Disponibilidade | Um utilizador a bloquear os outros | Limites por visitante, limites de tamanho e de tempo |

Ficam fora do âmbito: pagamentos reais (a compra é simulada), ataques distribuídos e o acesso físico
ou administrativo à VM.

## 3. Proteções existentes

### Caminho de um pedido

```
Browser ──HTTPS──> Caddy ──> Core (sessão, CSRF, papel) ──token de 2 min──> Ticketing / Notification
```

O browser nunca recebe o JWT. Guarda apenas um cookie com um identificador aleatório. O Core traduz a
sessão num token de curta duração, que só circula na rede interna.

| Área | Proteção | Onde |
|---|---|---|
| Passwords | BCrypt com custo 10; entre 15 caracteres e 72 bytes | `services/core/internal/api/auth.go` |
| Contas | O login e o registo não revelam se um email existe: a resposta é igual e o BCrypt corre sempre | `login`, `signup` |
| Staff | Só criado no arranque a partir de variáveis de ambiente; nunca pelo registo público (MI-05) | `ProvisionTestStaff` |
| Sessão | 256 bits aleatórios; a base de dados só guarda o SHA-256; expira após 30 min sem uso ou 8 h | `createSession`, `loadSession` |
| Cookie | `__Host-`, `Secure`, `HttpOnly`, `SameSite=Lax`; o identificador muda no login | `setSessionCookie` |
| CSRF | Token por sessão e verificação exata do `Origin` em todas as escritas | `checkCSRF` |
| Autorização | Papel `PASSENGER` ou `STAFF` verificado no Core e de novo em cada serviço | `requirePassenger`, `staffMutation`, `requireRole` |
| Isolamento | O utilizador vem sempre da sessão ou do token; campos desconhecidos no pedido são recusados pelo Core | `decodeAuthRequest`, `authenticate` |
| Token interno | HS256, `exp` obrigatório, algoritmo fixo, chave com pelo menos 32 bytes | `services/*/internal/api/auth.go`, `main.go` |
| SQL | Todos os valores são parâmetros; só se concatenam nomes de colunas fixos e marcadores `?` | `internal/store` |
| HTML | O React escapa o texto; o único HTML injetado é uma ilustração do próprio repositório | `SiteChrome.jsx` |
| Força bruta | Por 15 min: 5 logins por email, 30 logins e 5 registos por visitante | `auth_limits.go` |
| Idempotência | `UNIQUE` na chave, dentro da mesma transação do efeito (NFR3) | `services/ticketing/internal/store` |
| Segredos | Só em variáveis de ambiente ou no ambiente `development` do GitHub | `cd.yml`, `.env.example` |
| Dados pessoais | Os registos não guardam emails, passwords nem cookies | `structuredLogger` |

## 4. Problemas encontrados e corrigidos

| ID | Gravidade | Problema | Correção |
|---|---|---|---|
| SEC-01 | **Alta** | Os limites de login eram partilhados por todos. O Core via sempre o endereço do Caddy, por isso 31 pedidos anónimos a `/api/auth/csrf` impediam qualquer pessoa de entrar durante 15 min. | O Core passa a aceitar o `X-Forwarded-For` só das redes do Docker e o Caddy só o aceita do Tailscale Funnel. Em IPv6 conta a rede /64. |
| SEC-02 | Média | Na VM, o Core estava exposto em HTTP na porta 5000. Na stack local, o RabbitMQ (com password por omissão), o Ticketing e o Notification ficavam acessíveis a toda a rede. | Só a 8443 fica exposta. As restantes portas escutam apenas em `127.0.0.1`. |
| SEC-03 | Média | Sem cabeçalhos de segurança: nada limitava a origem dos scripts nem impedia mostrar a app dentro de outro site. | Content-Security-Policy, `X-Frame-Options`, `nosniff`, `Referrer-Policy`, `Permissions-Policy` e, no endereço público, HSTS. |
| SEC-04 | Média | O Ticketing e o Notification aceitavam chaves JWT curtas, incluindo a do `.env.example`. Quem a conhecesse podia assinar um token de staff. | Mínimo de 32 bytes, como no Core. Com uma chave curta, as rotas protegidas respondem `401` e as públicas continuam a funcionar (NFR1). |
| SEC-05 | Baixa | O Ticketing lia corpos de qualquer tamanho, e o Ticketing e o Notification não limitavam o tempo de leitura e escrita. | Máximo de 16 KB por pedido e limites de tempo no servidor. |
| SEC-06 | Baixa | O Core repetia um `X-Request-ID` de qualquer tamanho nos registos e na resposta. | Máximo de 128 caracteres, como nos outros serviços. |
| SEC-07 | Média | Na imagem usada na VM, o Core corria como `root`. | Corre como utilizador `app`. Testado também com um volume antigo criado por `root`. |
| SEC-08 | **Alta** | O Go 1.23 já não recebe correções e havia bibliotecas com falhas conhecidas, três delas críticas no cliente RabbitMQ. | Go 1.26, Alpine 3.24 com pacotes atualizados, Gin 1.12, `amqp091-go` 1.14, `jwt` 5.3.1 e `x/net`, `x/crypto` e `x/text` atuais. |

A mudança do Go 1.23 para o 1.26 foi aprovada por João Canais em 2026-12-11 (AGENTS.md §2).

### Prova da SEC-01

Dois contentores com endereços diferentes, ambos através do Caddy:

| Passo | Antes | Depois |
|---|---|---|
| Atacante faz 31 pedidos | 30 × `200`, 1 × `429` | 30 × `200`, 1 × `429` |
| Outra pessoa tenta entrar | **`429`** | `200` |
| Atacante inventa um `X-Forwarded-For` | — | `429`: o endereço inventado é ignorado |
| Outro visitante pelo Funnel (porta 8080) | — | `200` |

Os testes `TestLimitsAreSeparatePerClientBehindTheProxy`,
`TestLimitsIgnoreForwardedHeaderFromUntrustedPeer` e `TestLimitsGroupIPv6ByNetwork` impedem que o
problema volte. No Funnel, o endereço foi simulado na stack local.

### Proteções que não chegavam à VM

O primeiro deploy destas correções passou no CI, mas a verificação na VM mostrou que os cabeçalhos de
segurança não estavam lá. O Compose não deteta alterações ao `Caddyfile`, por ser um ficheiro montado,
e o Caddy continuava com as regras antigas. O `cd.yml` passou a recriar o Caddy em cada deploy e falha
se o endereço público não enviar a Content-Security-Policy (PR #124).

### Verificação na VM

Feita a 2026-12-11, depois do deploy do PR #124 (`f765b1c`,
[run 48833508534](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48833508534)):

| Verificação | Resultado |
|---|---|
| Cabeçalhos de segurança no endereço público, incluindo HSTS | Presentes; `Server` e `Via` removidos |
| Registo, login, carteira e notificações de um passageiro | `200` |
| Passageiro numa rota de staff | `403` |
| Pedido com token CSRF errado | `403` |
| Carteira depois de terminar a sessão | `401` |
| Porta 5000 a partir da rede da VM | Sem resposta; a 8443 responde |

Não se confirmou na VM que os limites de login são separados por visitante (SEC-01). Testá-lo obriga a
esgotar o limite de um endereço. A prova é a da stack local, com a mesma configuração do Caddy.

## 5. Riscos que ficam

| Risco | Porque se aceita ou o que falta |
|---|---|
| O runner da VM é self-hosted num repositório público. Um pull request de fora pode tentar correr código na VM. | O GitHub pede hoje aprovação só a quem contribui pela primeira vez. **Recomendação:** exigir aprovação a todos os colaboradores externos (Settings → Actions → General). |
| `develop` e `main` não têm proteção de ramo. | **Recomendação:** exigir CI verde e uma revisão antes do merge. |
| A pesquisa de segredos e os alertas Dependabot estão desligados no GitHub. | **Recomendação:** ligar ambos; são gratuitos em repositórios públicos. |
| 6 vulnerabilidades em Vite, Vitest, esbuild e dependências. | Só existem na máquina de quem desenvolve e no CI; não entram na imagem. Corrigi-las exige versões major (decisão D4 da spec 031). |
| O Node 20, usado só para construir a WebApp, já não tem suporte. | Não chega à imagem final. Mudar de versão exige aprovação da equipa (AGENTS.md §2). |
| Há um aviso do Go (GO-2026-7038) só corrigido no Go 1.27. | O govulncheck confirma que o nosso código não usa a parte afetada. |
| Cinco passwords erradas bloqueiam o login dessa conta até 15 min, mesmo para o dono. | É o preço de travar a força bruta sem email de recuperação. As sessões abertas continuam a funcionar. |
| Os limites estão em memória: perdem-se quando o Core reinicia. | Há uma só instância do Core à escala da demonstração (MI-08). |
| O QR contém o identificador do bilhete. Quem o fotografar pode apresentá-lo. | A validação consome a viagem e deteta repetições na mesma viagem. Um QR temporário fica como trabalho futuro. |
| O tráfego entre contentores não é cifrado. | Fica na rede interna do Docker, numa só máquina. |
| As ações do GitHub e as imagens base usam etiquetas, não resumos fixos. | Aceite nesta escala; fixá-las fica como trabalho futuro. |
| Um pedido com sessão válida recebeu um `401` isolado durante os testes. | Não se repetiu em 3000 pedidos nem em 330 mil operações na base de dados. A causa é desconhecida. O acesso foi recusado, não concedido. |

## 6. Como repetir

Com a stack local a correr (`docs/authentication.md`):

```sh
python3 deploy/security-check.py --env-file deploy/.env   # 34 ataques à aplicação
sh deploy/k6/run.sh deploy/.env                           # idempotência sob carga
```

Os limites de login são por endereço. Reiniciar o contentor do Core entre execuções.

Análise do código, em Docker:

```sh
docker run --rm -v "$PWD/services:/src:ro" golang:1.26 sh -c '
  go install golang.org/x/vuln/cmd/govulncheck@v1.1.4
  go install github.com/securego/gosec/v2/cmd/gosec@v2.30.0
  for s in core ticketing notification; do cp -r /src/$s /w-$s; cd /w-$s; govulncheck ./...; gosec -quiet ./...; done'
docker run --rm -v "$PWD":/repo:ro zricethezav/gitleaks:v8.21.2 git /repo --redact --log-opts="--all"
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock aquasec/trivy:0.58.1 image --severity HIGH,CRITICAL <imagem>
```

O gitleaks assinala 8 valores em `test-evidence/` e `convo_log_files/`. São chaves de idempotência de
testes, não segredos.

O job `security-scan` do CI repete o govulncheck, o gosec e o npm audit em cada pull request. Mostra o
resultado sem bloquear, porque uma vulnerabilidade publicada de um dia para o outro não deve impedir
um deploy.

## 7. O que os 34 ataques cobrem

| Área | Exemplos |
|---|---|
| Autenticação | Password curta, pedir o papel `STAFF` no registo, descobrir emails existentes |
| Sessão | Atributos do cookie, fixação de sessão, reutilizar o cookie depois de sair |
| Autorização | 12 rotas protegidas sem sessão; passageiro em 7 rotas de staff; staff em rotas de passageiro |
| CSRF | Sem token, token de outra sessão, outro `Origin`, sem `Origin` |
| Isolamento | Usar a chave de compra de outro, apagar a subscrição de outro, enviar `user_id` no pedido |
| Token interno | `alg: none`, outra chave, chave do exemplo, expirado, sem `exp`, sem `sub`, papel inventado |
| Entrada | SQL, caminhos e HTML nas rotas públicas; corpos e cabeçalhos enormes |
| Rede | Rotas internas do Ticketing pelo proxy; portas internas a partir da rede local |
| Força bruta | Passwords erradas repetidas na mesma conta |

## 8. Limitações da análise

- Foi feita pela própria equipa com apoio de IA. Não substitui um teste de intrusão independente.
- Os ataques correram na stack local. Na VM só se fizeram as verificações da secção 4, para não a
  perturbar.
- As ferramentas só conhecem vulnerabilidades já publicadas à data da execução.
- A leitura do QR com uma câmara real não foi testada com a nova política de conteúdos. Só se confirmou
  que o leitor abre sem erros.
