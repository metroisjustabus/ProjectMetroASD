# Plan - Security Scan and k6 Load Test

## Objective

Evidence for #92: static security analysis of the code and concurrency behaviour of purchase and
validation through the real request path.

## Decisions (need human approval)

| ID | Question | Recommendation |
|---|---|---|
| D1 | Where do the k6 scripts live? There is no top-level `tests/` folder, and AGENTS.md §3.6 asks before creating one. | `deploy/k6/`, next to the compose file and `seed-demo.py` they run against. No new top-level folder. |
| D2 | Where is the test report? There is no test report yet. | New `docs/report/testes-seguranca-carga.md`, next to the other report files. Whoever writes the final report links or copies it. |
| D3 | Which path do the k6 requests take? | The real one: HTTPS through Caddy (`https://localhost:8443`) → Core → Ticketing, with the browser session and CSRF. k6 runs in Docker (`grafana/k6`) on the compose network. |
| D4 | npm audit lists 8 vulnerabilities, all in dev-only packages (vite, vitest, esbuild and their dependencies); production dependencies have 0. Fixing them needs major upgrades of Vite and Vitest. | Accept and document: they are not shipped in the image, and a major upgrade the day before delivery is a risk. |
| D5 | gosec lists 12 findings: 11 × G104 (ignored `Close()` errors on error paths) and 1 × G202 (SQL concatenation in Notification `MarkSent`, which only adds `?` placeholders; values are bound). | Accept and document as false positives / accepted risk; no code change. |
| D6 | How much load? | 20 virtual users, one request each, sent together, per test. Demo scale (MI-08): correctness under concurrency matters, not throughput. |

## Work Sequence

1. Record the scans (already run on `develop` at `72531f6`, 2026-12-10).
2. Write the two k6 scripts and a small runner.
3. Run them against the local compose stack; check the result through the API and the Ticketing
   database.
4. Write the report, the AI log and the PR (`Closes #92`).

## Risks

- A fresh RabbitMQ container does not start on the developer machine (`.erlang.cookie: eacces`).
  The local compose broker volume works and is used.
- Sign-in needs HTTPS and an `Origin` header; k6 sets both and skips TLS verification for the
  local self-signed certificate only.
