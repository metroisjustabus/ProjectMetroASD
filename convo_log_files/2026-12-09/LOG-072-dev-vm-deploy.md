# LOG-072 — Ambiente de dev na VM do DEI com a app completa (spec 023)

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompts (redação revista, sem credenciais)

1. "Já tenho a VM. Que passos devo seguir para lá colocar a aplicação? Recebi esta mensagem do meu colega." + captura: "Só tens de criar um runner com a label prod ou dev e depois alterar o CD para fazer deploy on push no ambiente que escolheres." / "Usa o Tailwind, como eu usei, para que qualquer um de nós consiga aceder à aplicação pelo link.".
2. (dados de uma segunda VM do DEI, com credenciais iniciais — não reproduzidos aqui)
3. "O endereço é metroisjustabus-dev.dei.uc.pt."
4. Respostas: ambiente "Dev"; serviços "App completa (Recommended)".
5. Passos na VM colados pelo membro (aviso de chave SSH, login, `curl` em falta, instalação do Docker e do Tailscale, 404 no link de login, escolha da tailnet, `tailscale status`).
6. "O meu objetivo é o ambiente de dev. Devo avisar o meu colega de alguma coisa?" + captura do colega ("Também pode ser; basta trocares o nome.").
7. "Podes gerar; está aprovado."

## Resultado

- O agente leu o CD: deploy sem label (qualquer runner), só a imagem do Core; prod inexistente. "tailwind" era o Tailscale (`PUBLIC_HOST` já era um nome `*.ts.net`).
- Guiou a preparação da VM (palavra-passe, Docker, Tailscale na tailnet da equipa).
- Spec 023 aprovada; CI publica também Ticketing e Notification; compose de dev com 5 serviços; CD só no runner `dev`; guia `docs/deploy-dev-vm.md`; secret `RABBITMQ_PASSWORD` criado.
- Testado localmente; falta o merge, mudar o `PUBLIC_HOST` e registar o runner (T5).
