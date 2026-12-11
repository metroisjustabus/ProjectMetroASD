# Plan - Web App: Passenger Notifications

## Decisions (Sofia, 2026-12-08)

| # | Decision | Notes |
|---|---|---|
| D1 | **Add `type` to `GET /api/notifications`** (`DELAY`, `CANCELLATION`, `DIVERSION`, `RESOLVED`) | Taken from the last part of `deduplication_key` (`user:disruption:TYPE`), so no migration. Additive change to the contract of spec 013. |
| D2 | **English everywhere** (team decision, 2026-12-08) | Portuguese texts were first proposed, but MI-09 (`docs/requirements.md`) says "Single language (English)". Asked in the team chat, the team decided to follow it: the page is in English and the notification texts stay in English as in spec 013. João Canais will translate his pages. |
| D3 | **Stacked branch** `feature/M3-webapp-notifications` from `feature/M3-notification-fault-tolerance`, with `origin/develop` merged in | Needed for D1. Becomes PR 6 of the chain; #61 is not changed. |
| D4 | **Design only on the new page** | Styles scoped to the notifications page, using the `design/` tokens. The shell and ticket pages are not restyled (other owners). |

## Proposals (confirmed when this spec is approved)

| # | Proposal | Why |
|---|---|---|
| P1 | **Test with mocked `fetch`** (Vitest + Testing Library, as spec 006): the contract example returned by the API appears on the page. Plus one manual compose run (event published → notification visible in the page), recorded as evidence. | A full end-to-end test in CI (browser + 3 services + broker) is too big for the deadline. |
| P2 | **FR9 out**: the page shows whatever notifications exist; ticket notifications do not exist until IN-01 is decided. The PR says FR9 stays pending. | AGENTS.md §9.1: IN-01 is a team decision. |
| P3 | **No mark-as-read and no polling**: a "Refresh" button reloads the list. | Not asked by #62; `READ` has no endpoint. |
| P4 | **Dev access through a Vite proxy** `/notification` → `localhost:8082` (rewrite drops the prefix), overridable with `NOTIFICATION_PROXY_TARGET`; the client base URL can be overridden with `VITE_NOTIFICATION_URL`. | Same pattern as `/ticketing` (spec 006). `/api` already goes to Core. |
| P5 | **Parkinsans loaded once in `web/index.html`** (Google Fonts link, as in `design/index.html`) and used only by the new page. | AGENTS.md §9.6 requires the design font; other pages keep theirs until they are restyled. |

## Approach

1. Backend (Notification): `type` in the domain model and the JSON response; contract and tests
   updated.
2. Web: client `web/src/api/notification.js`, page `pages/passenger/Notifications.jsx`, tab in
   `App.jsx`, proxy in `vite.config.js`, styles following `design/`.
3. Tests: Go tests for `type` and texts; Vitest tests for the client and the page states.
4. Manual check with compose; AI log LOG-076 (was LOG-038); `docs/issues/62-*.md`.

## Risks

- **AGENTS.md §3.2** lists Web App → Notification for "subscriptions and preferences" only, and
  the team has not confirmed it yet (review of PR #59). This page reads notifications too; the
  team should confirm the wording covers it.
- If PRs #58–#61 change in review, this branch needs them merged forward again.
- Without the Core publishing disruption events (Rafa), the page is empty outside tests and the
  manual run.
- No login yet: the page asks to log in unless a token is placed in `localStorage`.
