# LOG-072 — Ambiente de dev na VM do DEI com a app completa (spec 023)

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompts (texto integral, sem credenciais)

1. "ja tenho a vm, o que fazer agora para meter na vm, recebi esta mensagem do meu colega" + captura: "a unica coisa que tens de fazer é criar um runner e por a label de prod ou dev e depois modificar o cd para dar deploy on push para a que quiseres fazer" / "Usa tailwind como eu usei para qualquer um de nos conseguir aceder a App pelo link".
2. (dados de uma segunda VM do DEI, com credenciais iniciais — não reproduzidos aqui)
3. "metroisjustabus-dev.dei.uc.pt esta"
4. Respostas: ambiente "Dev"; serviços "App completa (Recommended)".
5. Passos na VM colados pelo membro (aviso de chave SSH, login, `curl` em falta, instalação do Docker e do Tailscale, 404 no link de login, escolha da tailnet, `tailscale status`).
6. "mas eu quero fazer dev, digo alguma coisa?" + captura do colega ("ou isso, é so trocares o nome").
7. "gera tu aprovo"

## Resultado

- O agente leu o CD: deploy sem label (qualquer runner), só a imagem do Core; prod inexistente. "tailwind" era o Tailscale (`PUBLIC_HOST` já era um nome `*.ts.net`).
- Guiou a preparação da VM (palavra-passe, Docker, Tailscale na tailnet da equipa).
- Spec 023 aprovada; CI publica também Ticketing e Notification; compose de dev com 5 serviços; CD só no runner `dev`; guia `docs/deploy-dev-vm.md`; secret `RABBITMQ_PASSWORD` criado.
- Testado localmente; falta o merge, mudar o `PUBLIC_HOST` e registar o runner (T5).
