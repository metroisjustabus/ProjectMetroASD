# LOG-123 — Ajuste visual da página inicial

- **Data:** 2026-12-11
- **Membro:** Rafael Gomes
- **Ferramenta:** ChatGPT / Codex
- **Fase:** Implementação / testes
- **Contexto:** Spec 017 (SH-05, FR5); capturas da página inicial em desktop.

## Pedido e decisões

O membro identificou que a ilustração animada do autocarro só aparecia depois de fazer scroll
e pediu que a disposição da página fosse mais compacta, de modo a vê-la logo ao abrir.

## Trabalho do agente

- Analisou o CSS da página inicial e reproduziu a disposição com a sessão Staff e três partidas.
- Compactou o espaçamento vertical e o planeador em desktop, mantendo os controlos, o estado
  de ocupação, as partidas e a expansão de resultados. Em ecrãs desktop mais baixos, a
  ilustração passou para o espaço abaixo do título; em mobile manteve a disposição em coluna.
- Ajustou a fase inicial da animação para o autocarro entrar já visível, sem alterar a duração do
  ciclo nem o comportamento de movimento reduzido.
- Criou três testes Playwright de regressão visual com respostas de teste determinísticas.

## Validação

- Antes: limite inferior da cena aproximadamente a 1213 px, numa janela de 1909 × 953 px.
- Depois: cena até aproximadamente 903 px nessa janela, com as três partidas reproduzidas.
- Testes Playwright: 3/3, em Chromium local contra Vite, com respostas simuladas (não E2E contra
  os serviços reais). Incluem uma quarta partida disponível por «Show more», os viewports
  1909 × 953 e 1366 × 768, movimento reduzido e a disposição mobile de 390 × 844.
- Lint, 188 testes WebApp e build passaram.
- Sem commit, push ou alteração ao ambiente deployed nesta sessão.

## Métricas

- **Autonomia:** POR COMPLETAR (não medida).
- **Tempo humano:** POR COMPLETAR (não medido).
