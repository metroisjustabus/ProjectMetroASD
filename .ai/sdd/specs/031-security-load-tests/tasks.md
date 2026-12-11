# Tasks - Security Scan and k6 Load Test

Branch `feature/M3-security-load-tests` from `develop` at `72531f6`.

## Task Checklist

- [x] **T1 - Scans** (SL-01): gosec and npm audit in Docker; findings and decisions.
  - Run on 2026-12-10 before the spec, read-only: gosec v2.21.4 → core 6, ticketing 4,
    notification 2 (11 × G104 low, 1 × G202 medium); npm 10.8.2 / Node 20.20.2 → 8 dev-only
    (3 critical, 1 high, 3 moderate, 1 low), 0 with `--omit=dev`.
- [x] **T2 - k6 scripts** (SL-02, SL-03, SL-04): `lib.js`, `purchase.js`, `validation.js`, `run.sh`.
- [x] **T3 - Run** against the local compose stack; database counts; check that a broken
  idempotency would be caught (run once with a different key per request and see more than one ticket).
- [x] **T4 - Report** `docs/report/testes-seguranca-carga.md` (SL-01, SL-05).
- [x] **T5 - Evidence:** AI log entry, Plano_Tarefas if a row exists, PR `Closes #92`. No commit or
  push until the human asks.

## Completion Criteria

All tasks checked; acceptance of SL-01…SL-05 met; spec moves to `implementation:done`.

## Evidence (2026-12-10, local)

- T1: findings and decisions in `docs/report/testes-seguranca-carga.md` §1 (D4, D5: accepted, no code
  or dependency change).
- T2: `deploy/k6/lib.js`, `purchase.js`, `validation.js`, `run.sh` (k6 v0.57.0 in Docker, on Caddy's
  network namespace). k6 has no `Intl`, so the Lisbon service date is computed with the EU DST rule;
  checked against `Intl` for 6 instants, including both changeovers.
- T3: stack `docker compose -p metro62 --env-file deploy/.env -f deploy/docker-compose.local.yml up
  --build -d --wait` (5 services healthy). Purchase: 20 concurrent → 1 × 201 + 19 × 200, one ticket
  id, wallet 1, DB 1 `purchase_requests` row and 1 ticket. Validation: 20 concurrent → 1 × 201 +
  19 × 200, one validation id `ACCEPTED`, journeys 10 → 9, occupancy 0 → 1, history 1, DB 1 row.
  Negative control (`KEY_MODE=distinct`): 20 × 201, 20 tickets.
- T4: `docs/report/testes-seguranca-carga.md`.
- T5: AI log LOG-085 (LOG-084 is used on `feature/M3-sdd-specs-review`, issue #94). No Plano_Tarefas
  row exists for #92. PR to open by the human (`Closes #92`).

## Extension (2026-12-11, requested by João Canais)

João Canais asked for the security task to be completed, fixing whatever was found and documenting it
for the report. The approved phases above are unchanged; this extension records what was added. D5
(no code change for the gosec findings) still holds for G104; the two G202 are now annotated in code.

- [x] **E1 - Wider analysis:** code review, govulncheck, trivy, gitleaks and attacks on the running
  stack (`deploy/security-check.py`, 34 checks).
- [x] **E2 - Fixes SEC-01 to SEC-08**, with tests. Go 1.23 -> 1.26 approved by João Canais on
  2026-12-11 (AGENTS.md §2).
- [x] **E3 - CI:** `security-scan` job, informative.
- [x] **E4 - Report:** `docs/report/seguranca.md`.
- [ ] **E5 - Dev VM:** after the deploy, confirm sign-in through the Funnel and that visitors have
  separate limits there. Sign-in, security headers and the closed port 5000 confirmed on 2026-12-11;
  separate limits were only proved on the local stack.
- [x] **E7 - Deploy reloads Caddy:** found while checking E5 on 2026-12-11. The VM kept the old
  Caddyfile; `cd.yml` now recreates Caddy and checks the security headers.
- [ ] **E6 - Review** by Sofia Saraiva (spec owner) or another member.
