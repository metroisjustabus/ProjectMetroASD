# Plan - Web App Design System

## Objective

Give every web app page one visual language and one component set before tasks 15–19 build
their pages.

## Proposed Decisions

| ID | Question | Recommendation |
|---|---|---|
| D20 | Styling approach: plain CSS with variables, Tailwind, or a component library (MUI, Chakra)? | Plain CSS variables + own small components: no new dependency (`AGENTS.md` §2), full control, light/dark with `prefers-color-scheme`. |
| D21 | Brand colour and palette | Brand yellow `#FAC85A` with navy ink `#191428`; background `#F7F6F2`, surface `#FFFFFF`, muted `#625D72`, border `#E6E3EC` (palette inspired by the GO Coimbra site, chosen by João Canais on 2026-12-03). Line colours from `docs/seed/01` (L1 `#1F5FAD`, L2 `#D7262E`, L3 `#6BB33F`/`#5FA334`, L4 `#8C8C8C`) used **only** for lines, badges and maps; badge text white on L1/L2, ink on L3/L4. Contrast checked: navy on yellow 11.5:1, navy on white 17.9:1, muted on white 6.3:1. Preview: `docs/design/index.html`. |
| D22 | Status semantics | Success `#1E7B4F` (LOW, ACTIVE, ACCEPTED, on time), warning `#A15C00` (MEDIUM, DELAYED, DUPLICATE), danger `#B3261E` (FULL, CANCELLED, EXPIRED, REJECTED), info `#1F5FAD` (DIVERTED, notices). Always text + icon/shape, never colour only. |
| D23 | Typography | **Parkinsans** (Google Fonts) — headings 600, body 400, buttons/menus 500; body 16 px, section titles up to 36 px, hero up to 52 px; tabular numbers for times and prices. Replaces the earlier system-font proposal at the team's request (Open Sans was also tried). |
| D24 | Navigation / routing | `react-router-dom` (new dependency, needs approval) for passenger area (Rede, Viagens, Bilhetes, Notificações) and staff area (Back-office), with the staff area guarded by role. Alternative without dependency: hash-based switch. |

## Work Sequence

1. Team reviews the preview page and D20–D24 → `plan:approved`.
2. requirements → design → tasks, each approved by a human.
3. Implement on `feature/M3-webapp-design-system`; PR to `develop` (no merge by the agent).
4. Announce to Rafa and João Dias; pages from tasks 15–19 and spec 006 use the components.

## Validation Plan

- Contrast WCAG AA (4.5:1 text) for every token pair in light and dark, checked with a script.
- Component tests (Vitest, approved in spec 006): unavailable state, badge text for every status.
- Lint and build green.

## Evidence To Retain

Preview link, PR, CI run, `docs/AI_LOGS.md` + `convo_log_files/` entry.

## Risks And Mitigations

| Risk | Mitigation |
|---|---|
| Others start pages before the components exist | Publish tokens + `docs/design-system.md` first (small PR), components second |
| Disagreement on look | Decisions are the team's; preview page shown before approval |

## Exit Criteria

Design system merged to `develop` by a human, used by the first feature page, documented.

## Preview

Visual preview of this proposal (private, share from claude.ai): https://claude.ai/artifact/4otfJh6zqSH3mjqLb2aSZs
