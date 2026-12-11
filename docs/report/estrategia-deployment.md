# Estratégia de deployment

> **Estado:** em produção desde 2026-12-11, em https://debian.tail19f1b3.ts.net (issue [#36](https://github.com/metroisjustabus/ProjectMetroASD/issues/36), spec
> `036-production-deployment`). Operação: [deploy-prod.md](../deploy-prod.md).

## 1. Escolha: Blue/Green

Existem duas cópias da aplicação, a azul e a verde. Só uma recebe visitantes. A versão nova arranca na
cópia parada, é testada, e só depois o Caddy passa os visitantes para ela. A anterior fica
parada, pronta para voltar.

| Estratégia | Vantagem | Porque sim ou não neste projeto |
|---|---|---|
| Rolling | Gasta menos recursos | Precisa de várias réplicas. Com uma por serviço, cada atualização parava a app |
| **Blue/Green** | Troca sem parar a app e retrocesso em menos de um minuto | **Escolhida.** Precisa de duas cópias, mas os três serviços gastam pouca memória (cerca de 60 MB na stack local) |
| Canary | Testa a versão nova com poucos utilizadores | Precisa de muito tráfego e de métricas para comparar versões. A demonstração não tem nenhum dos dois |

## 2. Ambientes

| | Development | Production |
|---|---|---|
| Origem | Push na `develop` | Push na `main`, com aprovação de uma pessoa |
| Estratégia | Substitui os contentores | Blue/Green |
| Configuração e segredos | Ambiente `development` do GitHub | Ambiente `production`, com valores próprios |
| Dados | Dados de teste, que qualquer membro pode alterar | Volumes próprios, só com a rede da seed |
| Endereço | `metroisjustabus-dev.tail19f1b3.ts.net` | `debian.tail19f1b3.ts.net` |
| Servidor | VM do DEI | Servidor `debian` de outro membro da equipa |

## 3. Como sai uma versão

```
push main → CI (testes + imagens por SHA) → aprovação → cópia de segurança → arranca a cópia parada
→ testes → Caddy troca → verificação pública → a versão anterior fica de reserva
```

Cada imagem é identificada pelo SHA do commit. A etiqueta `latest` nunca é usada num deploy. Se a
versão nova falhar antes da troca, os visitantes não dão por nada. Se falhar depois, o Caddy volta
atrás.

## 4. Retrocesso

| Situação | O que fazer | Dados |
|---|---|---|
| A versão nova não arranca ou falha os testes | Nada: a anterior continua a servir | Intactos |
| Problema descoberto depois da troca | Um comando aponta o Caddy para a cópia anterior | Mantêm-se, incluindo as compras recentes |
| A reserva já não existe, ou é preciso recuar mais | Lançar de novo o SHA de uma versão antiga | Mantêm-se |
| Base de dados danificada | Repor a cópia de segurança, à mão | Perde-se o que entrou depois da cópia |

## 5. Bases de dados

As duas cópias usam as mesmas bases SQLite, por isso:

- uma migração só pode acrescentar. O que deixar de ser usado é removido numa versão seguinte;
- durante a troca, a idempotência (NFR3) impede compras, validações e notificações repetidas.

## 6. Ensaios e primeira versão

**Primeira versão:** commit `656b445` (PR #128), aprovada no ambiente `production` e verificada no
endereço público: página com cabeçalhos de segurança, login de staff e de passageiro, carteira e
notificações. Para provar no vídeo que é a versão em produção, o cabeçalho `X-Release` mostra o commit.

**No servidor de produção** (`debian`, Debian 13), com os segredos de produção e o tráfego a passar pela
porta real:

| Caso | Resultado |
|---|---|
| Primeira versão | No ar em 1 min 14 s |
| Troca, retrocesso e nova troca, com visitantes e compras a decorrer | 14 187 leituras e 783 compras sem nenhuma falha; 783 bilhetes |

O ensaio foi apagado no fim, para a produção começar com a base de dados vazia.

**No Mac de um membro da equipa**, com a aplicação real e imagens locais:

| Caso | Resultado |
|---|---|
| Seis trocas seguidas com visitantes e compras a decorrer | 18 786 leituras e 748 compras sem nenhuma falha; 748 bilhetes |
| Versão nova avariada | Recusada pelos testes; os visitantes ficaram na anterior |
| Configuração do Caddy sem cabeçalhos de segurança | Recusada antes da troca |
| Falha depois da troca | Voltou sozinho à versão anterior, sem pedidos perdidos |
| Retrocesso pedido à mão | Funciona, sem precisar de segredos |

Em dois ensaios com a carga a passar pela porta do Mac houve cortes de cerca de 10 segundos durante a
troca. Não aconteceram dentro da rede do Docker nem no servidor Linux, por isso são do Docker Desktop.

## 7. Limitações

- Há um só servidor de produção. A estratégia evita paragens por atualização, não por avaria.
- A troca reinicia a contagem dos limites de login.
- O RabbitMQ e o Caddy não têm segunda cópia. Atualizá-los causa uma paragem curta.
