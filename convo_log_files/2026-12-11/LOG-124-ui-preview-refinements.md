# LOG-124 — Refinamentos da interface e pré-visualização local

- **Data:** 2026-12-11
- **Membro:** Rafael Gomes
- **Ferramenta:** ChatGPT / Codex
- **Fase:** Implementação / testes
- **Contexto:** Capturas da gestão de rede e da validação Staff; seguimento de LOG-123.

## Pedido do membro

Centrar o texto dos botões da gestão da rede, explorar uma apresentação mais clara para
a escolha da viagem de validação, colocar o autocarro mais abaixo para que a barra de
estado das linhas não surja no primeiro ecrã e disponibilizar uma pré-visualização antes do PR.

## Implementação

- Centrado o texto das cinco tabs de gestão da rede sem alterar as tabs de linhas dos passageiros.
- Reutilizado o picker do design com opção de filtro por hora, sentido, estado ou identificador.
  As viagens aparecem ordenadas por hora, com sentido e estado; as partidas coincidentes
  têm referências distintas. O UUID completo continua disponível quando a viagem é escolhida.
- Mantida a seleção da instância real, a limpeza da seleção na mudança de linha/data, o fluxo
  de confirmação explícita da validação e a proteção idempotente.
- Ajustado o hero ao espaço visível real depois do cabeçalho, que varia por perfil e tamanho
  da janela. O autocarro mantém-se visível em desktop, e a barra das linhas começa abaixo
  desse ecrã; em mobile mantém-se a disposição em coluna.
- Criada uma stack Compose local isolada com Core, Ticketing, Notification, RabbitMQ, Web e
  HTTPS, usando dados e credenciais de teste próprios, sem tocar no ambiente deployed.

## Validação

- Lint, 190 testes WebApp, build passaram.
- Oito testes Playwright passaram contra a stack local: seis de layout com API simulada
  e dois de ponta a ponta com os serviços reais (compra, carteira, validação e ocupação +1).
- Verificações visuais em Chromium autenticado como Staff: tabs centradas, seletor aberto
  e filtrado por 10:00, e página inicial com a barra das linhas a começar no pixel 953
  numa janela com altura de 953 px.
- Stack local disponível em HTTPS na porta 8443, apenas no endereço loopback.

## Métricas

- **Autonomia:** POR COMPLETAR (não medida).
- **Tempo humano:** POR COMPLETAR (não medido).
- Sem commit, push ou PR; aguarda revisão do membro.

## Aprovação da publicação

Após a disponibilização da pré-visualização, o membro indicou que ficou fixe e autorizou explicitamente
o commit, push e abertura de um PR para `develop`. A issue [#135](https://github.com/metroisjustabus/ProjectMetroASD/issues/135) foi criada para rastrear estes ajustes, sem duplicar as issues já concluídas.
