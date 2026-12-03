# Plan - Web App: Ticket Store and Wallet

## Objective

Passenger UI for FR10/FR11 on top of the Ticketing API from spec 003.

## Proposed Decisions

| ID | Question | Where it is open | Recommendation |
|---|---|---|---|
| D16 | How does the web app reach Ticketing (one origin or several)? | `docs/architecture.md` open question 7 | Follow the team's gateway decision; until then use env var `VITE_TICKETING_URL`. |
| D17 | Add a React test framework (e.g. Vitest)? | LOG-011: no React test framework was added in M2 | Needs team approval (new dependency, `AGENTS.md` §2). Recommended: Vitest + Testing Library for the idempotency-key reuse and the "unavailable" state. |

## Work Sequence

1. Human approves D16–D17 → `plan:approved`.
2. `requirements.md` → `design.md` → `tasks.md`, each approved by a human.
3. Implement on `feature/M3-webapp-ticket-store` (issue #27) after spec 003 is merged.
4. PR to `develop`, AI log entry, `.status` → `implementation:done`.

## Validation Plan

- Lint and build in CI.
- If D17 approved: tests for key reuse on retry and the unavailable state.
- Manual check against a running Ticketing service, with screenshots as evidence.

## Evidence To Retain

As in spec 003, with `Issue #27` / `Fixes #27`.

## Risks And Mitigations

| Risk | Mitigation |
|---|---|
| Login (task 15) not ready | Read the token through one small auth helper; use a dev token while testing |

## Exit Criteria

Store and wallet working against the API, lint/build green, PR approved by a human, AI log recorded.

## Approval

Approved by João Canais on 2026-12-03: all proposed decisions accepted as recommended.
