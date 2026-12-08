# M3 Subscriptions and Notification Preferences

## Source

- GitHub issue: #30 ([Task 26][FR18][FR19] Implementar subscrições e preferências)
- Plano_Tarefas task ID: 27
- Milestone: M3 - Notifications
- Requirements: FR18, FR19; related AM-13, IN-02, MI-07, NFR4, AGENTS.md section 6
- Owner: Sofia
- Priority: Medium

## Problem

Passengers cannot yet say what they want to be told about. Notification has no database, no
`subscriptions` / `notification_preferences` tables and no REST API; `contracts/openapi/notification.yaml`
is a placeholder. Issue #28 (matching) needs this data to decide who to notify.

## Intended Outcome (issue #30 acceptance criteria)

1. A passenger can create, read, change and remove subscriptions.
2. Notification preferences are stored and respected.
3. Invalid data is rejected with proper responses.
4. The main flows have tests.

## Candidate Scope

- SQLite database for Notification with versioned migrations (tables 15 and 16 of Dados_Seed).
- REST API for the passenger's own subscriptions and preferences, JWT-protected (decision D3 of
  spec 003: HS256, `JWT_SECRET`, claims `sub`, `role`, `exp`).
- OpenAPI contract `contracts/openapi/notification.yaml`.
- `/health` also checks the database.

"Respected" (criterion 2) is enforced by #28, which reads the preferences when matching; this spec
stores them and exposes a domain function #28 will call.

## Non-goals

- Matching events to passengers, the `notifications` table, delivery (#28).
- Web App screens (UI tasks of other members).
- Checking with Core that a line/stop/trip exists (see plan, decision 4).

## Dependencies

- Stacked on `feature/M3-rabbitmq-events` (spec 011), which is stacked on spec 010.
