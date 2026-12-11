# Ambiente de produção (spec 036, issue #36)

Guia para preparar o servidor de produção, lançar versões e voltar atrás. A escolha da estratégia está
em [estrategia-deployment.md](report/estrategia-deployment.md).

## Servidor atual

| | |
|---|---|
| Máquina | `debian` (Debian 13, 4 CPUs, 8 GB), de outro membro da equipa |
| Endereço público | https://debian.tail19f1b3.ts.net (Tailscale Funnel → `127.0.0.1:8080`) |
| Runner | `runner-ASD`, utilizador `jld`, etiqueta `prod` |
| Ambiente GitHub | `production`, aprovado por João Canais; só a `main` lança |
| App anterior | Compose `deploy` de 2026-12-09, parada e sem arranque automático. Pode ser apagada pelo dono do servidor |

## 1. Preparar o servidor (uma vez, por quem o administra)

**Requisitos:** Linux x64 (Ubuntu 22.04 ou mais recente), 2 GB de RAM, 10 GB livres, acesso de saída à
internet e um utilizador com `sudo`. Não é preciso abrir portas de entrada.

**Porta 8080:** tem de estar livre em `127.0.0.1`.

1. Instalar o Docker:

   ```bash
   sudo apt update && sudo apt install -y curl git ca-certificates
   curl -fsSL https://get.docker.com | sudo sh
   sudo usermod -aG docker "$USER"      # sair e voltar a entrar
   ```

2. Criar o endereço público com certificado válido (Tailscale Funnel):

   ```bash
   curl -fsSL https://tailscale.com/install.sh | sh
   sudo tailscale up --hostname metroisjustabus   # entrar na tailnet da equipa
   sudo tailscale funnel --bg 8080
   tailscale funnel status                        # mostra o endereço https://....ts.net
   ```

   Se o servidor já tiver um domínio e HTTPS próprios, encaminhar esse HTTPS para `127.0.0.1:8080`.

3. Instalar o runner do GitHub com a etiqueta `prod`. Um admin do repositório gera os comandos e o token
   em Settings → Actions → Runners → New self-hosted runner. O token dura uma hora:

   ```bash
   ./config.sh --url https://github.com/metroisjustabus/ProjectMetroASD --token <token> \
     --name metroisjustabus-prod --labels prod --unattended
   sudo ./svc.sh install "$USER" && sudo ./svc.sh start
   ```

O repositório é público e este runner executa código nesse servidor. Antes de o ligar, um admin deve
exigir aprovação para todos os colaboradores externos, em Settings → Actions → General.

## 2. Configurar o GitHub (uma vez, por um admin do repositório)

Settings → Environments → New environment → `production`:

| Nome | Tipo | Valor |
|---|---|---|
| `PUBLIC_ORIGIN` | variável | O endereço público, sem `/` no fim |
| `JWT_SECRET` | secret | Novo: `openssl rand -hex 32` |
| `RABBITMQ_PASSWORD` | secret | Novo: `openssl rand -hex 24` (só letras e números) |
| `AUTH_STAFF_EMAIL` | secret | Email da conta de staff de produção |
| `AUTH_STAFF_PASSWORD` | secret | Nova, entre 15 caracteres e 72 bytes |

Não reutilizar valores de development. Em **Required reviewers**, escolher quem aprova os lançamentos.
Em **Deployment branches**, permitir só a `main`.

Mudar `AUTH_STAFF_PASSWORD` depois da primeira versão não muda a password da conta já criada.

O RabbitMQ só aplica `RABBITMQ_PASSWORD` quando cria o volume, na primeira versão. Mudar esse secret
depois faz os serviços deixarem de falar com o broker: é preciso mudar também a password dentro do
RabbitMQ (`rabbitmqctl change_password metro <nova>`).

## 3. Lançar uma versão

1. Merge do PR `develop` → `main`.
2. O CI testa e publica as três imagens com o SHA do commit.
3. Uma pessoa aprova o job `deploy-prod`.
4. `deploy/release-prod.sh` faz o resto e falha sem mexer nos visitantes se a versão nova não passar nos
   testes.

Confirmar a versão que está no ar:

```bash
curl -sI https://<endereço>/health | grep -i x-release
```

## 4. Voltar atrás

GitHub → Actions → **CD Production** → Run workflow → `rollback`. No servidor, o equivalente é
`deploy/release-prod.sh --rollback`.

Volta à versão anterior sem perder dados. Só existe uma versão de reserva, e um lançamento falhado ocupa
o lugar dela. Nesse caso, ou para recuar mais, usar a ação `release` com o SHA completo de uma versão
antiga da `main`. As imagens já existem, por isso não há nova construção.

Ver o que está no ar e o histórico: a mesma página, ação `status`.

## 5. Cópias de segurança

Antes de cada versão são guardadas as três bases de dados no volume `metro-prod-backups`. Ficam as
últimas cinco. Estão no mesmo servidor, por isso não protegem contra a perda do disco.

Repor uma cópia **apaga o que entrou depois dela**. Só em último caso, com a aplicação parada:

```bash
docker run --rm -v metro-prod-backups:/b alpine ls /b            # escolher a cópia
docker ps --format '{{.Names}}' | grep -E 'metro-prod-(blue|green)' | tee ativos.txt | xargs docker stop
docker run --rm -v metro-prod-backups:/b -v metro-prod-core-data:/core \
  -v metro-prod-ticketing-data:/ticketing -v metro-prod-notification-data:/notification alpine sh -c '
  for s in core ticketing notification; do
    rm -f /$s/$s.db-wal /$s/$s.db-shm; cat /b/<cópia>/$s.db > /$s/$s.db; done'
xargs docker start < ativos.txt
```

## 6. Regra para migrações

Durante a troca, e depois de um retrocesso, a versão antiga usa a base de dados já migrada. Por isso uma
migração só pode acrescentar. O que deixar de ser usado remove-se numa versão seguinte.
