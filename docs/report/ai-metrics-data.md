# Dados das métricas de uso de IA

Gerado por `bash docs/report/ai_metrics.sh` (spec 007, MX-03). Só entram na média os
registos com valores numéricos; "POR COMPLETAR" conta como em falta.

Registos no resumo: **19**.

## Todos os registos

### Por Membro

| Membro | Registos | Com autonomia | Autonomia média | Com tempo | Tempo humano total (min) |
|---|---:|---:|---:|---:|---:|
| JLD43 (por confirmar) | 1 | 0 | — | 0 | 0 |
| JLDuni / Rodrigo R. (por confirmar) | 1 | 0 | — | 0 | 0 |
| João Canais | 7 | 5 | 71% | 5 | 185 |
| João Dias | 1 | 1 | 90% | 1 | 15 |
| Rafael Gomes | 3 | 3 | 70% | 3 | 100 |
| Rafael Mota | 1 | 1 | 80% | 1 | 20 |
| Rodrigo R. | 3 | 1 | 85% | 1 | 45 |
| Sofia Saraiva | 2 | 0 | — | 0 | 0 |

### Por Fase

| Fase | Registos | Com autonomia | Autonomia média | Com tempo | Tempo humano total (min) |
|---|---:|---:|---:|---:|---:|
| Arquitetura / Estrutura | 1 | 0 | — | 0 | 0 |
| Backend / Seed | 2 | 2 | 70% | 2 | 80 |
| DevOps / CD | 1 | 0 | — | 0 | 0 |
| DevOps / CI | 3 | 2 | 82% | 2 | 30 |
| Documentação / Processo | 1 | 0 | — | 0 | 0 |
| Governance / IA | 2 | 1 | 80% | 1 | 30 |
| Governance / Planeamento | 1 | 1 | 60% | 1 | 60 |
| Processo / Git | 2 | 1 | 85% | 1 | 15 |
| Requisitos | 3 | 2 | 78% | 2 | 75 |
| Setup / Estrutura | 1 | 0 | — | 0 | 0 |
| Testing / CI | 1 | 1 | 75% | 1 | 25 |
| Ticketing | 1 | 1 | 60% | 1 | 50 |

### Por Ferramenta

| Ferramenta | Registos | Com autonomia | Autonomia média | Com tempo | Tempo humano total (min) |
|---|---:|---:|---:|---:|---:|
| ChatGPT Work / Codex | 3 | 3 | 70% | 3 | 100 |
| Claude Code (Opus 5.5) | 5 | 3 | 75% | 3 | 105 |
| Claude Code (Opus) | 1 | 1 | 85% | 1 | 45 |
| Claude Code | 1 | 1 | 90% | 1 | 15 |
| Cursor / Claude 3.5 | 1 | 1 | 80% | 1 | 20 |
| Gemini 3.5 Pro | 1 | 1 | 70% | 1 | 30 |
| GitHub Copilot | 1 | 1 | 60% | 1 | 50 |
| POR COMPLETAR | 6 | 0 | — | 0 | 0 |

## Só registos com evidência verificada

Excluídos por referirem commits ou PRs que não existem: LOG-003, LOG-004, LOG-005.

### Por Membro

| Membro | Registos | Com autonomia | Autonomia média | Com tempo | Tempo humano total (min) |
|---|---:|---:|---:|---:|---:|
| JLD43 (por confirmar) | 1 | 0 | — | 0 | 0 |
| JLDuni / Rodrigo R. (por confirmar) | 1 | 0 | — | 0 | 0 |
| João Canais | 6 | 4 | 74% | 4 | 135 |
| Rafael Gomes | 3 | 3 | 70% | 3 | 100 |
| Rodrigo R. | 3 | 1 | 85% | 1 | 45 |
| Sofia Saraiva | 2 | 0 | — | 0 | 0 |

### Por Ferramenta

| Ferramenta | Registos | Com autonomia | Autonomia média | Com tempo | Tempo humano total (min) |
|---|---:|---:|---:|---:|---:|
| ChatGPT Work / Codex | 3 | 3 | 70% | 3 | 100 |
| Claude Code (Opus 5.5) | 5 | 3 | 75% | 3 | 105 |
| Claude Code (Opus) | 1 | 1 | 85% | 1 | 45 |
| Gemini 3.5 Pro | 1 | 1 | 70% | 1 | 30 |
| POR COMPLETAR | 6 | 0 | — | 0 | 0 |

## CI/CD (GitHub Actions)

Últimas 97 execuções (`gh run list --limit 500`); os números mudam com novas execuções.

| Workflow | Execuções | Sucesso | Falha | Cancelada | Outras | Taxa de sucesso |
|---|---:|---:|---:|---:|---:|---:|
| .github/workflows/cd.yml | 2 | 0 | 2 | 0 | 0 | 0% |
| CD Pipeline - MetroIsJustABus | 19 | 11 | 6 | 1 | 1 | 58% |
| CI | 51 | 47 | 3 | 0 | 1 | 92% |
| test-runner | 25 | 24 | 0 | 1 | 0 | 96% |
