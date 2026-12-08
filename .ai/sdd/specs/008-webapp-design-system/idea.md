# Web App Design System

## Source

- Task plan ID: — (new; to add to `docs/planning/Plano_Tarefas.md`)
- Issue: #48 — [Design][WebApp] Guia de design visual comum da web app
- Milestone: M3
- Requirements: FR2–FR5, FR10–FR16 (all UI pages), NFR1 (unavailable states), MI-09 (Europe/Lisbon)
- Owner: João Canais
- Priority: Alta (blocks a consistent UI for tasks 15–19)

## Problem

Five UI tasks are split across three people (Rafa: login and network consultation; João Dias:
live tracking and staff back-office; João Canais: ticket store and wallet). The current web app
is one page with inline styles. Without a shared design, each page will look and behave
differently, and states that the requirements care about (service unavailable, occupancy,
disruptions, ticket status) will be shown in different ways.

## Intended Outcome

- One documented visual language: colour tokens (light and dark), typography, spacing, radius.
- One set of shared React components every page uses: buttons, cards, status badges, line badge,
  tables, form fields, empty / loading / unavailable states, app shell with passenger and staff
  navigation.
- Fixed meaning for every status colour (occupancy, ticket, disruption, validation), never by
  colour alone (accessibility).
- A visual preview the team can look at, and a PR checklist item "uses the design system".

## Candidate Scope

- `docs/design-system.md`: the rules (tokens, components, do / don't, accessibility, copy in pt-PT).
- `web/src/styles/tokens.css` + `web/src/components/ui/*`: the shared components.
- App shell with navigation; replace the demo page.
- PR template checklist item.

## Non-goals

- The feature pages themselves (tasks 15–19 and spec 006).
- Login logic (task 15).

## Open Questions For Planning

See D20–D24 in `plan.md`.
