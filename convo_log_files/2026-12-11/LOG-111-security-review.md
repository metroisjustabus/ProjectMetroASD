# LOG-111 — Revisão de segurança

- **Data:** 2026-12-11
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

> Redação revista; não é uma transcrição literal (ver LOG-083).

## Pedidos

1. Corrigir os PRs da Sofia, fazer a tarefa de segurança, corrigir todos os problemas encontrados e
   documentar a segurança para o relatório.
2. Fechar também as issues já concluídas e dizer o que falta fazer.

## Decisões humanas

| Pergunta | Decisão |
|---|---|
| Passar do Go 1.23, sem correções de segurança, para o Go 1.26? (AGENTS.md §2) | Sim |
| Libertar espaço em disco e reiniciar o Docker para acabar os testes? | Sim |

## O que o agente fez

1. Leu o código de autenticação, autorização, proxy, armazenamento e deploy.
2. Reproduziu o bloqueio do login para todos os visitantes antes de o corrigir.
3. Correu gosec, govulncheck, trivy, gitleaks e npm audit.
4. Corrigiu SEC-01 a SEC-08 e escreveu testes.
5. Criou `deploy/security-check.py` e correu-o na stack local: 34 em 34.
6. Repetiu os testes Go, WebApp, k6, API e browser.
7. Escreveu `docs/report/seguranca.md`.

## Por confirmar

- Limites por visitante e login através do Funnel, na VM, depois do deploy.
- Revisão por outro membro da equipa.
