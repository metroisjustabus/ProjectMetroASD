# LOG-073 — Acesso público à app de dev com Tailscale Funnel (spec 023, DV-08)

- **Data:** 2026-12-09
- **Membro:** João Canais
- **Ferramenta:** Claude Code (Opus 5.5)

## Prompts (texto integral)

1. (captura do aviso "Your connection to this site is not secure") "e isto"
2. "okok"
3. "este link so da no meu pc!!! corrige, Possivelmente a tua ligacao nao ser segura é por causa da tua vm nao estar a usar um funnel do tailscale"

## Resultado

- Causa: os nomes `*.ts.net` só resolvem dentro da tailnet; o certificado era da CA interna do Caddy.
- Correção: entrada HTTP do Caddy em `127.0.0.1:8080` para o Funnel; origem de login configurável (`PUBLIC_ORIGIN`); passo `tailscale funnel` na VM.
- Testado localmente com um proxy TLS a imitar o Funnel: login de staff com CSRF e cookie Secure, Core → Ticketing.
